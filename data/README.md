# Demo fixtures

Post these with `curl.exe` and `--data-binary "@data/<file>"`.
Accounts that exist: `harbor-cafe`, `ridge-clinic`, `north-depot`.
Price: **units × 5** cents.

| File | Scenario | Expected |
| --- | --- | --- |
| `batch-three.json` | One reading per customer | 3 stored (2 + 3 + 1 units). |
| `batch-three.json` (again) | Duplicates | Same 3 rows; `duplicates` +3. |
| `batch-harbor.json` | Harbor readings for a clear bill | +10 units on harbor (4+2+4). |
| `batch-bad.json` | Unknown account | API may accept; worker fails until attempts hit 5. |
| `reading-late.json` | Reading after a statement is ready | New row stored; ready statement total unchanged. |
| `statement-harbor.json` | Bill for harbor over the demo window | After three + harbor batches: **12 units → 60 cents**. |
| `statement-ridge.json` | Bill for ridge | After three batch only: **3 units → 15 cents**. |

Clean slate before a timed demo so these numbers stay true.

`rls-proof.sql` is not an HTTP fixture — run it as `relay_current_account` after readings exist to show each `app.current_account` only sees its own rows.
