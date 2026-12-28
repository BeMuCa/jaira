package desk

import (
	"reflect"

	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// AddItem adds a new item. ID, AddedAt and Retired of it are ignored.
func (d *Desk) AddItem(it model.Item) (store.ItemRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	it = it.Clean()
	if err := it.Validate(); err != nil {
		return store.ItemRow{}, invalid(err)
	}
	now := d.now()
	it.ID, it.AddedAt, it.Retired = d.store.NextItemID(), now, false
	if err := d.commit(now, journal.ItemAdded, it); err != nil {
		return store.ItemRow{}, err
	}
	row, _ := d.store.Item(it.ID)
	return row, nil
}

// ItemChange names the fields of an item to change. Fields that are nil stay as
// they are.
type ItemChange struct {
	Name          *string
	Category      *string
	Tags          *[]string
	Copies        *int
	DailyFeeCents *int64
	DepositCents  *int64
	Notes         *string
}

func (c ItemChange) apply(it model.Item) model.Item {
	set(&it.Name, c.Name)
	set(&it.Category, c.Category)
	set(&it.Tags, c.Tags)
	set(&it.Copies, c.Copies)
	set(&it.DailyFeeCents, c.DailyFeeCents)
	set(&it.DepositCents, c.DepositCents)
	set(&it.Notes, c.Notes)
	return it.Clean()
}

func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

// EditItem changes an item. A new fee also counts for the loans that are open,
// because fees are computed when the item comes back.
func (d *Desk) EditItem(id string, change ItemChange) (store.ItemRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	old, ok := d.store.Item(id)
	if !ok {
		return store.ItemRow{}, notFound("item", id, "")
	}
	it := change.apply(old.Item)
	if err := it.Validate(); err != nil {
		return store.ItemRow{}, invalid(err)
	}
	if it.Copies < old.Out {
		return store.ItemRow{}, refuse(CodeCopiesInUse, id, old.Out, it.Copies)
	}
	if reflect.DeepEqual(it, old.Item) {
		return old, nil
	}
	if err := d.commit(d.now(), journal.ItemEdited, it); err != nil {
		return store.ItemRow{}, err
	}
	row, _ := d.store.Item(id)
	return row, nil
}

// RetireItem takes an item out of lending for good. Copies that are still lent
// can be returned as usual.
func (d *Desk) RetireItem(id string) (store.ItemRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	it, ok := d.store.Item(id)
	if !ok {
		return store.ItemRow{}, notFound("item", id, "")
	}
	if it.Retired {
		return store.ItemRow{}, answer(Refused, CodeItemRetired, "item_already_retired", id)
	}
	if err := d.commit(d.now(), journal.ItemRetired, store.Ref{ID: id}); err != nil {
		return store.ItemRow{}, err
	}
	row, _ := d.store.Item(id)
	return row, nil
}
