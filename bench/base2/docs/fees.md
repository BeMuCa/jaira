# Fees

An item has a fee per day and a deposit. The fee of a loan is settled when the
item comes back.

1. **Days.** Count the calendar days from the day the item was lent to the day it
   came back. The day of lending does not count, the day of the return does. An
   item that comes back on the same day costs one day.
2. **Late days.** Days after the due day cost half of the fee per day on top. The
   due day is the one that is valid at the return, so renewals move it.
3. **Rounding.** The extra for all late days is computed in one sum. Half a cent
   is rounded down.
4. **Limit.** The fee is never higher than the deposit. Items without a deposit
   have no limit.

The hour does not matter, only the calendar day at the library. Days on which the
library is closed count like all others. The fee per day is the one the item has
at the return.

## Example

Fee per day 1.25, deposit 60.00, lent on 2 March, due on 9 March:

| Returned on | Days | Late days | Fee |
|---|---|---|---|
| 2 March | 1 | 0 | 1.25 |
| 3 March | 1 | 0 | 1.25 |
| 9 March | 7 | 0 | 8.75 |
| 10 March | 8 | 1 | 10.00 + 0.62 = 10.62 |
| 11 March | 9 | 2 | 11.25 + 1.25 = 12.50 |
| 2 June | 92 | 85 | 60.00 (limit) |

"Fee so far" of an open loan is the fee it would have if it came back today.
