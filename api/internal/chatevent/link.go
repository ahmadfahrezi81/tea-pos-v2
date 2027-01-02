package chatevent

// Link is what a message points at (Step 75), stored in its metadata as {kind, id}, never as an
// address: each app opens it its own way. A new kind is a line here, in the handler's resolve,
// and in packages/chat/links.ts.
type Link struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

const (
	LinkDay         = "day"           // store_daily_summaries.id
	LinkPayPeriod   = "pay_period"    // the period's first day, 2026-11-17
	LinkPayout      = "payout"        // payroll_payouts.id
	LinkWhatsNew    = "whats_new"     // a version in What's new
	LinkWaiting     = "waiting"       // everything still to approve ("all"): the Assistant's only
	LinkPermissions = "permissions"   // Account, Permissions ("all")
	LinkBalance     = "balance_check" // Finance's balance check ("all")
	LinkSupply      = "supply"        // the Supply screen ("all"), or its counting ("check")
)

// LinkApps are the apps whose screens hold a link's kind, as resolveLinks opens them; nil when any will do.
func LinkApps(kind string) []string {
	switch kind {
	case LinkSupply:
		return []string{"backoffice", "center"}
	case LinkDay, LinkPayPeriod, LinkWaiting, LinkBalance:
		return []string{"backoffice"}
	}
	return nil
}
