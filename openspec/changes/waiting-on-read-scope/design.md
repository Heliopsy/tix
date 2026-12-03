# Design

The store fills the fields with no authority, as it fills everything. The service hides what the
caller may not read at the one place every returned task already passes through (`present`, which
also sets `web_url`), after the transaction, so audit entries keep the whole task.

Cost: nothing when the policy says the caller reads every project (`Policy.ReadsEveryProject`, true
for any actor not pinned to a project). Otherwise one batched read of the dependencies' projects
(`TaskHomes`) per answer and one policy check per distinct project, never one per row or edge.

Event payloads of `dependency.add` and `dependency.remove` still carry the dependency's reference to
the subscribers of the waiting task's project. Filtering them per subscriber across the poll, the
direct subscription and the WebSocket hub is a separate change.
