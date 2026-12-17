## ADDED Requirements

### Requirement: A person changes their own picture

Any signed-in person or agent, whatever its role, SHALL be able to set and remove its own
picture, through the `avatar.self` action, which requires `task:read`. A token pinned to a
project SHALL be refused, because a picture shows across the tenant.

#### Scenario: A viewer sets their own picture

- **WHEN** a viewer uploads a PNG as their own picture
- **THEN** it is stored and their actor carries `avatar_image`

### Requirement: Only user administrators change another actor's picture

Setting or removing the picture of another actor SHALL require `user:admin`. It SHALL reach
people and agents of the tenant alike, and SHALL be refused for a person whose role is above what
the caller may grant. Anyone else SHALL be refused as forbidden and the picture left unchanged.

#### Scenario: A member cannot change another person's picture

- **WHEN** a member uploads a picture for another person of the tenant
- **THEN** it is refused as forbidden and that person's picture is unchanged

#### Scenario: An admin sets an agent's picture

- **WHEN** a tenant admin uploads a picture for an agent of the tenant
- **THEN** the agent carries `avatar_image`

### Requirement: Pictures are read within the tenant only

Any signed-in caller SHALL be able to read the picture of an actor of its own tenant, as it reads
the directory. An actor of another tenant, an unknown actor and an actor without a picture SHALL
all be not found, so a picture address discloses nothing outside the caller's tenant.

#### Scenario: A caller in another tenant asks for a picture

- **WHEN** a caller signed in to tenant B requests the picture of an actor of tenant A by its identifier
- **THEN** the answer is not found, the same as for an identifier that names nothing
