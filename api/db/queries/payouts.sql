-- name: ListPayouts :many
-- Payouts overlapping the range (a period across two months is in both), each with its person
-- and its totals summed from its approved rows, as the old app's list sums them.
SELECT p.id, p.user_id, p.status, p.start_date, p.end_date, p.paid_at,
    u.full_name, u.avatar_url,
    (COALESCE(c.slug, '') = 'SELLER_0' OR COALESCE(c.rate_per_cup, 0) = 0)::bool AS non_seller,
    COALESCE(cm.total, 0)::bigint AS commissions, COALESCE(cm.cups, 0)::bigint AS cups,
    COALESCE(cm.orders, 0)::bigint AS orders, COALESCE(cm.approved, 0)::int AS commissions_approved,
    COALESCE(cl.total, 0)::bigint AS claims, COALESCE(cl.approved, 0)::int AS claims_approved,
    (COALESCE(cm.pending, 0) + COALESCE(cl.pending, 0))::int AS pending
FROM payroll_payouts p
JOIN users u ON u.id = p.user_id
LEFT JOIN payroll_user_info i ON i.tenant_id = p.tenant_id AND i.user_id = p.user_id
LEFT JOIN payroll_commission_configs c ON c.id = i.commission_config_id
LEFT JOIN LATERAL (
    SELECT sum(total_commission) FILTER (WHERE status = 'approved') AS total,
        sum(total_cups) FILTER (WHERE status = 'approved') AS cups,
        sum(total_orders) FILTER (WHERE status = 'approved') AS orders,
        count(*) FILTER (WHERE status = 'approved') AS approved,
        count(*) FILTER (WHERE status = 'pending') AS pending
    FROM payroll_commissions WHERE payout_id = p.id
) cm ON true
LEFT JOIN LATERAL (
    SELECT sum(amount) FILTER (WHERE status = 'approved') AS total,
        count(*) FILTER (WHERE status = 'approved') AS approved,
        count(*) FILTER (WHERE status = 'pending') AS pending
    FROM payroll_claims WHERE payout_id = p.id
) cl ON true
WHERE p.tenant_id = @tenant_id AND p.start_date <= @to_date::date AND p.end_date >= @from_date::date
    AND (sqlc.narg(only_user)::uuid IS NULL OR p.user_id = sqlc.narg(only_user))
ORDER BY p.start_date DESC, u.full_name;

-- name: GetPayout :one
SELECT p.id, p.user_id, p.status, p.start_date, p.end_date, p.paid_at, p.payment_proof_url, p.notes,
    round(p.total_pay)::bigint AS sent, u.full_name, u.avatar_url, payer.full_name AS paid_by,
    round(coalesce(p.amount_before, 0))::bigint AS sent_before, p.payment_edited_at
FROM payroll_payouts p
JOIN users u ON u.id = p.user_id
LEFT JOIN users payer ON payer.id = p.paid_by
WHERE p.id = @id AND p.tenant_id = @tenant_id;

-- name: ListPayoutCommissions :many
SELECT pc.id, pc.date, pc.status, pc.total_cups, pc.total_orders, pc.rate_per_cup::bigint AS rate_per_cup,
    pc.total_commission::bigint AS total_commission, st.name AS store_name
FROM payroll_commissions pc
LEFT JOIN stores st ON st.id = pc.store_id
WHERE pc.payout_id = @payout_id AND pc.tenant_id = @tenant_id AND pc.user_id = @user_id
ORDER BY pc.date, st.name;

-- name: ListPayoutClaims :many
SELECT cl.id, cl.date, cl.status, cl.amount::bigint AS amount, cl.notes, cl.photo_url, cl.hours_worked,
    cc.name AS claim_type, cc.auto_threshold_hours AS threshold_hours
FROM payroll_claims cl
LEFT JOIN payroll_claim_configs cc ON cc.id = cl.claim_config_id
WHERE cl.payout_id = @payout_id AND cl.tenant_id = @tenant_id AND cl.user_id = @user_id
ORDER BY cl.date, cl.created_at;

-- name: PayoutStatusOn :one
-- The status of the person's payout covering the day: decisions stop once it is paid or skipped.
SELECT COALESCE((SELECT status FROM payroll_payouts
    WHERE tenant_id = @tenant_id AND user_id = @user_id AND start_date <= @date::date AND end_date >= @date::date
    LIMIT 1), '')::text;

-- name: GetCommissionRef :one
SELECT user_id, date, store_id FROM payroll_commissions WHERE id = @id AND tenant_id = @tenant_id;

-- name: SetCommissionStatus :exec
UPDATE payroll_commissions SET status = @status WHERE id = @id AND tenant_id = @tenant_id;

-- name: GetClaimRef :one
SELECT user_id, date FROM payroll_claims WHERE id = @id AND tenant_id = @tenant_id;

-- name: SetClaimStatus :exec
UPDATE payroll_claims SET status = @status WHERE id = @id AND tenant_id = @tenant_id;

-- name: ReviewDayCommissions :execrows
-- Only what is still pending: a decision already made a second ago is never overturned.
UPDATE payroll_commissions SET status = @status
WHERE tenant_id = @tenant_id AND user_id = @user_id AND date = @date AND status = 'pending';

-- name: ReviewDayClaims :execrows
UPDATE payroll_claims SET status = @status
WHERE tenant_id = @tenant_id AND user_id = @user_id AND date = @date AND status = 'pending';

-- name: LogActivity :exec
-- The old app's audit log, written the same way while both apps run.
INSERT INTO tenant_activity_logs (tenant_id, user_id, store_id, type, ref_id, ref_table, metadata)
VALUES (@tenant_id, @user_id, sqlc.narg(store_id), @type, sqlc.narg(ref_id), sqlc.narg(ref_table), @metadata);

-- name: CountPayPending :one
-- Every commission and claim still to approve, for the Pay chip's count on Home.
SELECT ((SELECT count(*) FROM payroll_commissions pc WHERE pc.tenant_id = @tenant_id AND pc.status = 'pending' AND pc.payout_id IS NOT NULL)
    + (SELECT count(*) FROM payroll_claims cl WHERE cl.tenant_id = @tenant_id AND cl.status = 'pending' AND cl.payout_id IS NOT NULL))::int;

-- name: ListPayWaiting :many
-- CountPayPending's rows themselves (the same WHERE, so the Pay chip and the list agree), newest
-- day first, a page at a time; optionally one person's, or a range of days. A claim may have no store.
SELECT w.kind, w.id, w.date, w.user_id,
    COALESCE(u.full_name, '')::text AS user_name,
    COALESCE(s.name, '')::text AS store_name,
    w.amount, w.cups,
    COALESCE(w.claim_type, '')::text AS claim_type,
    COALESCE(w.notes, '')::text AS notes
FROM (
    SELECT 'commission'::text AS kind, pc.id, pc.date, pc.user_id, pc.store_id,
        pc.total_commission::bigint AS amount, pc.total_cups AS cups, NULL::text AS claim_type, NULL::text AS notes
    FROM payroll_commissions pc
    WHERE pc.tenant_id = @tenant_id AND pc.status = 'pending' AND pc.payout_id IS NOT NULL
    UNION ALL
    SELECT 'claim'::text, cl.id, cl.date, cl.user_id, cl.store_id,
        cl.amount::bigint, 0, cc.name, cl.notes
    FROM payroll_claims cl
    LEFT JOIN payroll_claim_configs cc ON cc.id = cl.claim_config_id
    WHERE cl.tenant_id = @tenant_id AND cl.status = 'pending' AND cl.payout_id IS NOT NULL
) w
LEFT JOIN users u ON u.id = w.user_id
LEFT JOIN stores s ON s.id = w.store_id
WHERE (sqlc.narg(user_id)::uuid IS NULL OR w.user_id = sqlc.narg(user_id)::uuid)
    AND w.date BETWEEN @from_date::date AND @to_date::date
    AND (w.date, w.id) < (@cursor_date::date, @cursor_id::uuid)
ORDER BY w.date DESC, w.id DESC
LIMIT @row_limit;

-- name: PayWaitingByPerson :many
-- CountPayPending's rows per person, the most money first: the Assistant's waiting card.
SELECT w.user_id, COALESCE(u.full_name, '')::text AS name, COALESCE(u.avatar_url, '')::text AS avatar,
    count(*)::int AS items, sum(w.amount)::bigint AS amount
FROM (
    SELECT pc.user_id, pc.total_commission::bigint AS amount FROM payroll_commissions pc
    WHERE pc.tenant_id = @tenant_id AND pc.status = 'pending' AND pc.payout_id IS NOT NULL
    UNION ALL
    SELECT cl.user_id, cl.amount::bigint FROM payroll_claims cl
    WHERE cl.tenant_id = @tenant_id AND cl.status = 'pending' AND cl.payout_id IS NOT NULL
) w
LEFT JOIN users u ON u.id = w.user_id
GROUP BY w.user_id, u.full_name, u.avatar_url
ORDER BY amount DESC, name;

-- name: LockDecisionCommissions :many
-- A bulk decision's commissions, locked until its transaction ends, with their payout's status.
SELECT pc.id, pc.status, pc.total_commission::bigint AS amount, COALESCE(p.status, '')::text AS payout_status
FROM payroll_commissions pc
LEFT JOIN payroll_payouts p ON p.id = pc.payout_id
WHERE pc.tenant_id = @tenant_id AND pc.id = ANY(@ids::uuid[])
FOR UPDATE OF pc;

-- name: LockDecisionClaims :many
SELECT cl.id, cl.status, cl.amount::bigint AS amount, COALESCE(p.status, '')::text AS payout_status
FROM payroll_claims cl
LEFT JOIN payroll_payouts p ON p.id = cl.payout_id
WHERE cl.tenant_id = @tenant_id AND cl.id = ANY(@ids::uuid[])
FOR UPDATE OF cl;

-- name: DecideCommissions :execrows
-- Only what is still pending: a decision already made is never overturned.
UPDATE payroll_commissions SET status = @status
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND status = 'pending';

-- name: DecideClaims :execrows
UPDATE payroll_claims SET status = @status
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND status = 'pending';

-- name: CountPayoutPending :one
SELECT ((SELECT count(*) FROM payroll_commissions pc WHERE pc.payout_id = @id::uuid AND pc.tenant_id = @tenant_id::uuid AND pc.status = 'pending')
    + (SELECT count(*) FROM payroll_claims cl WHERE cl.payout_id = @id::uuid AND cl.tenant_id = @tenant_id::uuid AND cl.status = 'pending'))::int;

-- name: SettlePayout :execrows
-- Only a payout still pending: settling twice would rewrite who paid it, when, and the proof.
-- paid_at and paid_by are written for a skip too: who closed the period, and when.
-- total_pay holds what was really sent (task 104); v1 never reads it.
UPDATE payroll_payouts SET status = @status, paid_at = now(), paid_by = @paid_by,
    total_pay = COALESCE(sqlc.narg(sent)::bigint, total_pay),
    payment_proof_url = COALESCE(sqlc.narg(payment_proof_url), payment_proof_url),
    notes = COALESCE(sqlc.narg(notes), notes)
WHERE id = @id AND tenant_id = @tenant_id AND status = 'pending';

-- name: ChangePayoutPayment :execrows
-- A paid payout's amount sent, screenshot or note, set right (task 108); who paid it and when stay.
-- A new amount keeps the first one recorded beside it.
UPDATE payroll_payouts o
SET amount_before = coalesce(o.amount_before, nullif(payout_pay(o.id), @sent::bigint)),
    total_pay = @sent::bigint,
    payment_proof_url = coalesce(sqlc.narg(payment_proof_url), o.payment_proof_url),
    notes = sqlc.narg(notes),
    payment_edited_at = now(), payment_edited_by = @edited_by
WHERE o.id = @id AND o.tenant_id = @tenant_id AND o.status = 'paid';

-- name: PayoutsOwed :one
-- Whether anyone in the range is still to be paid something (task 108: the Pay tab opens there).
SELECT EXISTS (
    SELECT 1 FROM payroll_payouts p
    WHERE p.tenant_id = @tenant_id AND p.status = 'pending'
        AND p.start_date <= @to_date::date AND p.end_date >= @from_date::date
        AND COALESCE((SELECT sum(total_commission) FROM payroll_commissions WHERE payout_id = p.id AND status = 'approved'), 0)
            + COALESCE((SELECT sum(amount) FROM payroll_claims WHERE payout_id = p.id AND status = 'approved'), 0) > 0
)::bool;
