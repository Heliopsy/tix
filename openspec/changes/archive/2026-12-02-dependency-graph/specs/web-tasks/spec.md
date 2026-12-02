## ADDED Requirements

### Requirement: The task screen opens a dependency graph

The task screen SHALL carry a Graph link beside the Dependencies heading, whether or not the task waits on
anything, opening `/tasks/REF/deps/graph`.

#### Scenario: A task with only dependents

- **GIVEN** infra-2 waits on infra-1, which waits on nothing
- **WHEN** the reader opens infra-1
- **THEN** the Dependencies heading carries a link to `/tasks/infra-1/deps/graph`

### Requirement: The dependency graph is drawn without scripting

The graph screen SHALL draw the graph as inline SVG built on the server: what the task waits on to the
left, the task highlighted in the middle, what waits on it to the right, each task a link to its screen
coloured by its state category, and an arrow per edge. It SHALL list every edge as text, scroll sideways
only inside the drawing on a narrow screen, and lead back to the task.

#### Scenario: A chain

- **GIVEN** infra-1 waits on infra-2
- **WHEN** the reader opens `/tasks/infra-1/deps/graph`
- **THEN** the drawing links both tasks, infra-2 left of infra-1, and the list reads that infra-1 waits on infra-2
