package i18n

// english is the catalogue the other languages are measured against: every key
// is listed here first.
var english = map[string]string{
	// Around every page.
	"nav.items":   "Items",
	"nav.members": "Members",
	"nav.loans":   "Loans",
	"nav.logout":  "Log out",
	"pager.prev":  "Previous",
	"pager.next":  "Next",
	"pager.page":  "Page %d of %d",
	"pager.total": "%d in total",

	// Log in.
	"login.title":      "Log in",
	"login.token":      "Token",
	"login.submit":     "Log in",
	"login.unknown":    "This token is not known.",
	"login.wrong_role": "This token is not meant for the desk.",

	// Lists and the fields of the records.
	"search.label":     "Search",
	"search.submit":    "Search",
	"field.id":         "ID",
	"field.name":       "Name",
	"field.category":   "Category",
	"field.tags":       "Tags",
	"field.available":  "Available",
	"field.fee":        "Fee per day",
	"field.deposit":    "Deposit",
	"field.added":      "Added",
	"field.status":     "Status",
	"field.notes":      "Notes",
	"field.email":      "Email",
	"field.phone":      "Phone",
	"field.tier":       "Tier",
	"field.joined":     "Joined",
	"field.loans":      "Loans",
	"field.loan":       "Loan",
	"field.item":       "Item",
	"field.member":     "Member",
	"field.lent":       "Lent",
	"field.due":        "Due",
	"field.renewals":   "Renewals",
	"field.fee_so_far": "Fee so far",
	"available.count":  "%d of %d",

	// Values that the program keeps as a code.
	"status.active":    "active",
	"status.retired":   "retired",
	"status.blocked":   "blocked",
	"status.forgotten": "forgotten",
	"status.open":      "open",
	"status.overdue":   "overdue",
	"status.returned":  "returned",
	"tier.basic":       "basic",
	"tier.plus":        "plus",
	"tier.staff":       "staff",
	"member.former":    "former member",

	// Items.
	"items.title":   "Items",
	"items.empty":   "No items found.",
	"item.lend":     "Lend this item",
	"item.loans":    "Lent now",
	"item.no_loans": "All copies are here.",

	// Members.
	"members.title":   "Members",
	"members.empty":   "No members found.",
	"member.lend":     "Lend to this member",
	"member.loans":    "Open loans",
	"member.no_loans": "Nothing lent.",

	// The loans desk.
	"loans.title":         "Loans",
	"loans.lend":          "Lend",
	"loans.lend_submit":   "Lend",
	"loans.return":        "Return",
	"loans.return_submit": "Take back",
	"loans.open":          "Open loans",
	"loans.empty":         "Everything is here.",
	"loans.lent":          "%s: %s lent to %s, due on %s.",
	"loans.returned":      "%s: %s is back, the fee is %s.",

	// Pages that only say something.
	"message.back":        "Back to the items",
	"message.bad_request": "Bad request",
	"message.bad_form":    "The form could not be read.",
	"message.bad_sort":    "The list cannot be sorted that way.",
	"message.expired":     "Form expired",
	"message.try_again":   "Please go back, reload the page and try again.",
	"message.not_found":   "Not found",
	"message.no_item":     "There is no item %s.",
	"message.no_member":   "There is no member %s.",
	"message.no_page":     "There is no page at %s.",
	"message.internal":    "internal error",

	// What the desk answers when it says no.
	"error.no_item":              "no item %q",
	"error.no_member":            "no member %q",
	"error.no_loan":              "no loan %q",
	"error.member_blocked":       "%s is blocked",
	"error.member_forgotten":     "%s is a former member",
	"error.member_overdue":       "%s has an overdue loan",
	"error.loan_limit":           "%s has %d of %d possible loans",
	"error.item_retired":         "%s is retired",
	"error.item_already_retired": "%s is already retired",
	"error.no_copy_left":         "no copy of %s is left, copies: %d",
	"error.copies_in_use":        "%s has %d copies lent, copies cannot be %d",
	"error.email_taken":          "%s already has the email %s",
	"error.already_returned":     "%s was already returned",
	"error.loan_overdue":         "%s was due on %s",
	"error.renewal_limit":        "%s was already renewed %d times",
	"error.open_loans":           "%s still has open loans: %d",
}
