package journal

// TypeInfo describes an event type for the people who subscribe to it.
type TypeInfo struct {
	Type string   `json:"type"`
	When string   `json:"when"`
	Data []string `json:"data"` // the fields of the data
}

var (
	itemFields = []string{
		"id", "name", "category", "tags", "copies", "daily_fee_cents", "deposit_cents", "notes", "retired", "added_at",
	}
	memberFields = []string{"id", "name", "email", "phone", "tier", "joined_at", "blocked", "forgotten"}
	loanFields   = []string{"id", "item_id", "member_id", "lent_at", "due_on", "fee_cents", "renewals"}
)

// Catalogue lists all event types with their data. The table in docs/api.md says
// the same.
var Catalogue = []TypeInfo{
	{ItemAdded, "an item was added", itemFields},
	{ItemEdited, "an item was changed", itemFields},
	{ItemRetired, "an item was taken out of lending", []string{"id"}},
	{MemberAdded, "a member was added", memberFields},
	{MemberBlocked, "a member was blocked", []string{"id"}},
	{MemberUnblocked, "a member may borrow again", []string{"id"}},
	{MemberForgotten, "the personal data of a member was erased", []string{"id"}},
	{LoanLent, "an item was lent", loanFields},
	{LoanRenewed, "a loan was renewed", []string{"id", "due_on"}},
	{LoanReturned, "an item came back", []string{"id", "returned_at", "fee_cents"}},
	{LoanOverdue, "a loan is overdue, once per loan and day", []string{"id", "item_id", "member_id", "due_on", "day"}},
}

// Types lists all event types.
var Types = typesOf(Catalogue)

func typesOf(catalogue []TypeInfo) []string {
	types := make([]string, len(catalogue))
	for i, info := range catalogue {
		types[i] = info.Type
	}
	return types
}
