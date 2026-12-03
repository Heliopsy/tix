## ADDED Requirements

### Requirement: Connection deadlines

The server SHALL close a request's connection when its body or its answer has not finished within twice the request timeout, the event stream excepted, and SHALL close a kept-alive connection on which no request arrives within the idle timeout.

#### Scenario: A body that stops arriving

- **WHEN** a client sends a request announcing a body and then stops sending
- **THEN** the server closes the connection once twice the request timeout has passed

#### Scenario: An idle kept-alive connection

- **WHEN** a client keeps a connection open after an answer and sends nothing more
- **THEN** the server closes it after the idle timeout
