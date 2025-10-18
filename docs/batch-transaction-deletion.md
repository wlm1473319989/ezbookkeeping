# Batch Transaction Deletion

## Overview
The application now supports deleting multiple transactions in one action. Contributors can reuse the shared API from the backend and the multi-select workflow on both desktop and mobile to clear selected items without affecting the global “clear all” routines.

## Backend Endpoint
- **Route**: `POST /api/v1/transactions/delete/batch.json`
- **Request Body**:
  ```json
  {
    "ids": ["12345", "67890"]
  }
  ```
- **Rules**:
  - Accepts unique transaction IDs as strings; duplicates are ignored.
  - Rejects more than 200 IDs.
  - Each transaction must be editable in the current time window and cannot be a transfer-in record.
- **Response**: returns `true` on success and surfaces the same error codes as single deletion (`ErrTransactionTypeInvalid`, `ErrCannotDeleteTransactionWithThisTransactionTime`, etc.).

## Desktop UI Flow
1. Open the transaction list view and click the new “Select Transactions” icon beside the refresh button.
2. Checkbox columns appear; tick individual rows. The bulk helper bar shows the localized count and offers “Select Visible” / “Delete Selected”.
3. Confirm the dialog to remove the selected records. Successful operations trigger the standard snackbar message and refresh local totals.

## Mobile UI Flow
1. Tap the new square-check icon in the navbar (list view only). The add button is disabled while selection mode is active.
2. Tap list rows or checkboxes to mark items. A helper block above the list exposes the same select/delete actions available on desktop.
3. Confirm the prompt to delete. The store updates in-place and list heights are recalculated to keep scrolling smooth.

## Implementation Notes
- The shared Pinia store exposes `deleteTransactionsInBatch` to coordinate cache invalidation and downstream statistics.
- Selection state is reset automatically when the page switches away from the list tab, when filters reload, or after a batch action completes.
- Multi-select is not available in calendar mode, and permissions are unchanged from single delete (hidden accounts and locked periods still block removal).
