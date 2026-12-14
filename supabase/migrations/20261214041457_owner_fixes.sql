-- Task 108: a balance check is removed softly, never erased; a paid payout's amount can be changed,
-- keeping what was recorded before. Adds only: v1 never reads these.
ALTER TABLE public.finance_checks
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz,
    ADD COLUMN IF NOT EXISTS deleted_by uuid REFERENCES public.users(id);

ALTER TABLE public.payroll_payouts
    ADD COLUMN IF NOT EXISTS amount_before numeric(12,2),
    ADD COLUMN IF NOT EXISTS payment_edited_at timestamptz,
    ADD COLUMN IF NOT EXISTS payment_edited_by uuid REFERENCES public.users(id);
