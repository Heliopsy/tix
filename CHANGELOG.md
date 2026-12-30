# Changelog

## [0.80.0](https://github.com/Heliopsy/tix/compare/v0.79.0...v0.80.0) (2026-12-30)


### Features

* **access:** enforce task access levels in the read path behind a flag ([5e844bf](https://github.com/Heliopsy/tix/commit/5e844bf9a2d92c34f317cddbd1039c221250203e))
* **access:** explain an access decision from the API and the command line ([827b12c](https://github.com/Heliopsy/tix/commit/827b12c99eddd918fcec6e6327c236670594dc3c))
* **access:** hold agents and tokens to a visibility mode behind a flag ([1b8cc17](https://github.com/Heliopsy/tix/commit/1b8cc17c6dbd588f56f03cd85c4c3876667fd984))
* **access:** set agent and token visibility modes from every surface ([1a8f2e7](https://github.com/Heliopsy/tix/commit/1a8f2e780caf000e3a46fd46944f351bd76de236))
* **access:** set task levels and ceilings from the API and the command line ([b87ba18](https://github.com/Heliopsy/tix/commit/b87ba18ca125e93fa551ec8d11ea1cf5ab512825))
* **access:** show and change access levels in the browser and the terminal ([22d6b56](https://github.com/Heliopsy/tix/commit/22d6b560bdff9b7fc2c26d2b38d5e568bc6b7f73))
* per-tenant feature flags with an instance default ([402da6e](https://github.com/Heliopsy/tix/commit/402da6e1ef279c793045040c3a7486914e6a3649))
* **sso:** instance sign-in providers that tenants opt into ([#476](https://github.com/Heliopsy/tix/issues/476)) ([91a925c](https://github.com/Heliopsy/tix/commit/91a925c01e81a19a1a9512322a80ef1d01e6513c))
* **web:** manage instance providers and opt-ins in the browser ([#477](https://github.com/Heliopsy/tix/issues/477)) ([00d9b18](https://github.com/Heliopsy/tix/commit/00d9b1855f0c40ca85bbf1faa05eaf8b039cec54))
* **web:** show why somebody can see a task, from the task and actor screens ([11ed817](https://github.com/Heliopsy/tix/commit/11ed817282a6b8f51770b38e7ec5c63f29ef99e4))


### Bug Fixes

* **cmd:** print the ceilings in tix whoami -o json ([1986e9e](https://github.com/Heliopsy/tix/commit/1986e9ecc1157e4ea3f6e924ccce76254e3d2e67))

## [0.79.0](https://github.com/Heliopsy/tix/compare/v0.78.0...v0.79.0) (2026-12-23)


### Features

* **activity:** fold runs of work in the audit API and the terminal ([#459](https://github.com/Heliopsy/tix/issues/459)) ([4520f38](https://github.com/Heliopsy/tix/commit/4520f3825103e7a55f1771fab62736950a0cce3d))
* **activity:** word the feed, badges and facets in the reader's language ([#460](https://github.com/Heliopsy/tix/issues/460)) ([e86967f](https://github.com/Heliopsy/tix/commit/e86967f9aa530e773af43a63972a496382b462a8))


### Dependencies

* **deps:** bump the go-modules group across 1 directory with 9 updates ([#445](https://github.com/Heliopsy/tix/issues/445)) ([7a4f340](https://github.com/Heliopsy/tix/commit/7a4f3409d28cab73569ce22a445b19acc5dbfa3a))

## [0.78.0](https://github.com/Heliopsy/tix/compare/v0.77.0...v0.78.0) (2026-12-18)


### Features

* **activity:** answer the whole activity filter on the server ([#451](https://github.com/Heliopsy/tix/issues/451)) ([86eb1e8](https://github.com/Heliopsy/tix/commit/86eb1e8402ef45d70950de2e8b7d280bea338cb3))
* **tui:** read the stored activity log, filtered on the server ([#452](https://github.com/Heliopsy/tix/issues/452)) ([7296b65](https://github.com/Heliopsy/tix/commit/7296b65ff9bc4a4aaee4c8725f07f9fd9eab65f4))
* **web:** give Activity a real filter bar ([#453](https://github.com/Heliopsy/tix/issues/453)) ([725a611](https://github.com/Heliopsy/tix/commit/725a6115fca5790b25333c4bfc8a0a85e5534ce9))
* **workflows:** let a workflow limit the states a new task may start in ([#457](https://github.com/Heliopsy/tix/issues/457)) ([8d97fa7](https://github.com/Heliopsy/tix/commit/8d97fa702b5a4699344d312811a8a280ac28cf5d))

## [0.77.0](https://github.com/Heliopsy/tix/compare/v0.76.0...v0.77.0) (2026-12-17)


### Features

* **people:** rename handles and close the self-service token follow-ups ([#447](https://github.com/Heliopsy/tix/issues/447)) ([cb948c3](https://github.com/Heliopsy/tix/commit/cb948c3bd5910654106cb4206b67dd91741533d4))

## [0.76.0](https://github.com/Heliopsy/tix/compare/v0.75.0...v0.76.0) (2026-12-17)


### Features

* let people issue their own tokens and own agents ([#446](https://github.com/Heliopsy/tix/issues/446)) ([c4278dd](https://github.com/Heliopsy/tix/commit/c4278dd3c9fcb4d1a180ad0828186c4b24b91503))

## [0.75.0](https://github.com/Heliopsy/tix/compare/v0.74.0...v0.75.0) (2026-12-17)


### Features

* **auth:** pair the tix mobile app with a one-time QR code ([#443](https://github.com/Heliopsy/tix/issues/443)) ([c9cbe58](https://github.com/Heliopsy/tix/commit/c9cbe586a9dc308d049e266086cb16e3213e0433))
* **avatar:** profile pictures for people and agents ([#437](https://github.com/Heliopsy/tix/issues/437)) ([443388a](https://github.com/Heliopsy/tix/commit/443388a5b074fd54bb3f619bf7fb5d1c9b92f04c))
* per-project permissions with roles, grants and restricted projects ([#440](https://github.com/Heliopsy/tix/issues/440)) ([323cbfb](https://github.com/Heliopsy/tix/commit/323cbfb8a6a3f980b6178ae3850149122dcea10c))

## [0.74.0](https://github.com/Heliopsy/tix/compare/v0.73.0...v0.74.0) (2026-12-16)


### Features

* **auth:** self-service sign-up behind auth.signup, off by default ([977964a](https://github.com/Heliopsy/tix/commit/977964ad4295515e68aa3bfe0a8911f811192ae7))
* **sso:** let an SSO session switch to a tenant on the same identity provider ([#435](https://github.com/Heliopsy/tix/issues/435)) ([cfc47fc](https://github.com/Heliopsy/tix/commit/cfc47fcc7fc831d761b0b4eb49cabe3bc1e9f3f0))


### Bug Fixes

* **status:** report server uptime in whole seconds ([#441](https://github.com/Heliopsy/tix/issues/441)) ([553b564](https://github.com/Heliopsy/tix/commit/553b56498c05f4b4309ad08a4bf232e19646f734))
* **store:** fold case beyond ASCII in SQLite text search ([#439](https://github.com/Heliopsy/tix/issues/439)) ([8aeada1](https://github.com/Heliopsy/tix/commit/8aeada13300a2f5f625ed6e6fce45d1e632b6f38))
* **web:** keep the single sign-on form out of hx-boost ([#432](https://github.com/Heliopsy/tix/issues/432)) ([110a5de](https://github.com/Heliopsy/tix/commit/110a5de93d1972f8d89aceae38f19c143a5f7d22))
* **web:** send a refused single sign-on switch to the target's sign-in ([#438](https://github.com/Heliopsy/tix/issues/438)) ([5d05ac3](https://github.com/Heliopsy/tix/commit/5d05ac3937e0eb67545c8a834a7d645cc03040b0))

## [0.73.0](https://github.com/Heliopsy/tix/compare/v0.72.0...v0.73.0) (2026-12-14)


### Features

* list tix in MCP registries and agent plugin marketplaces ([#427](https://github.com/Heliopsy/tix/issues/427)) ([185852f](https://github.com/Heliopsy/tix/commit/185852f93d404ee4ad7393a98ae085e5d5729186))


### Bug Fixes

* go 1.27.5, more package managers refused by tix update, current image in docs ([#425](https://github.com/Heliopsy/tix/issues/425)) ([c8744a3](https://github.com/Heliopsy/tix/commit/c8744a3c088fea9c47336f488e6226a0df35abe1))
* **import:** read Taskwarrior exports and todo.txt files ([#426](https://github.com/Heliopsy/tix/issues/426)) ([99139ce](https://github.com/Heliopsy/tix/commit/99139ce41031525b5f2d744238dc84cbb1101ec7))


### Dependencies

* **deps:** bump playwright in /scripts/screenshots in the npm group ([3a3ab4f](https://github.com/Heliopsy/tix/commit/3a3ab4fcca6aa04c5348da52619310e74853e1ba))
* **deps:** bump the go-modules group with 5 updates ([8aa6e83](https://github.com/Heliopsy/tix/commit/8aa6e83aff1138066da1851193df77256f15e7bb))

## [0.72.0](https://github.com/Heliopsy/tix/compare/v0.71.7...v0.72.0) (2026-12-09)


### Features

* **web:** pick a new tenant's first admins row by row, by address or handle ([6000096](https://github.com/Heliopsy/tix/commit/60000964327e1b908104ddd234e861b8566676ea))

## [0.71.7](https://github.com/Heliopsy/tix/compare/v0.71.6...v0.71.7) (2026-12-09)


### Bug Fixes

* **web:** show why a first admin was refused when creating a tenant ([14b56f4](https://github.com/Heliopsy/tix/commit/14b56f4ffa3f6c8b987d494aae61d1b898060538))

## [0.71.6](https://github.com/Heliopsy/tix/compare/v0.71.5...v0.71.6) (2026-12-05)


### Bug Fixes

* answer a pinned token about another project as if it did not exist ([806c6f6](https://github.com/Heliopsy/tix/commit/806c6f6f7346f3c404cf2e52af855d427faf9cfa))
* **auth:** ask for the current code or a recovery code to remove a second factor ([ab24d86](https://github.com/Heliopsy/tix/commit/ab24d86bfe96846678c9dd0cbd0efcbdfae41a7b))
* hold agent tokens to their issuer and cap SSO and SCIM roles ([3795c9b](https://github.com/Heliopsy/tix/commit/3795c9b1f040ec495bf996397972f782a766e072))
* keep the refusal log for projects a pin hides ([3645131](https://github.com/Heliopsy/tix/commit/3645131660d0dec3950a63776a1b9f787cdc2897))
* **tui:** draw text from the data with its control characters escaped ([3ca4630](https://github.com/Heliopsy/tix/commit/3ca46302fc63271d21359501a6704595683da8b3))
* **tui:** offer comment edit and delete only where the service allows them ([082eae9](https://github.com/Heliopsy/tix/commit/082eae9c133b548cf44ce6e85ec05f08295c8c23))

## [0.71.5](https://github.com/Heliopsy/tix/compare/v0.71.4...v0.71.5) (2026-12-04)


### Bug Fixes

* bind ssh key sign-in to the server's own host and throttle sign-in posts ([420a9bb](https://github.com/Heliopsy/tix/commit/420a9bbc28643558f6113dbc235c08c2111ad189))
* bound minted credentials, IdP answers, connections and stored signing secrets ([9a7cb59](https://github.com/Heliopsy/tix/commit/9a7cb596e62a75c26751b5a4385580e0ad23487e))
* hold tokens to their owner's current role and tighten admin actions ([f867451](https://github.com/Heliopsy/tix/commit/f867451b242913809054238ac630001bc1ef981b))
* keep app passwords and calendar feeds a token mints within the token's scopes and lifetime ([c2b5d89](https://github.com/Heliopsy/tix/commit/c2b5d897c7adf4c7a3c2eace4dc3bf6454237e3d))
* keep narrow tokens off the second factor and recheck invites when used ([afd38ee](https://github.com/Heliopsy/tix/commit/afd38ee42d3d153d293bba42c5349c2272c5a2a4))
* **server:** close stalled request connections and idle keep-alives ([3846881](https://github.com/Heliopsy/tix/commit/3846881f1ae0f31fe50e7cfe55b9f85b30d22b58))
* **sso:** cap identity provider answers after decompression and share one discovery per issuer ([4367220](https://github.com/Heliopsy/tix/commit/4367220e0e530ff9282856fdfc7fbfde6492ecd0))
* **store:** mark the sealing purpose labels for gosec ([90cd73c](https://github.com/Heliopsy/tix/commit/90cd73c763c5482b9f761030b58b9c7620173cf9))
* **store:** seal webhook and channel signing secrets at rest ([4d51d07](https://github.com/Heliopsy/tix/commit/4d51d075d84f170090c6ed5f605718f1dc3e1007))
* verify release signatures and tighten a few defaults ([b521fdd](https://github.com/Heliopsy/tix/commit/b521fdd57d8e92b2dca80a2ff07981c8b1978931))


### Dependencies

* **deps:** bump the go-modules group with 5 updates ([c83ee6c](https://github.com/Heliopsy/tix/commit/c83ee6c1f6217d2089443e8374cd787c78b71dac))

## [0.71.4](https://github.com/Heliopsy/tix/compare/v0.71.3...v0.71.4) (2026-12-03)


### Bug Fixes

* keep project-pinned tokens inside their project and comments with their authors ([4e7bc59](https://github.com/Heliopsy/tix/commit/4e7bc59fa23cf8a2d047038ff857c4498deed5aa))
* **output:** show control characters in stored text as escapes ([e857258](https://github.com/Heliopsy/tix/commit/e8572584dcff40efeb97c1c2e64e3beba0e2677a))
* **sshd:** bound connections that have not signed in ([145c218](https://github.com/Heliopsy/tix/commit/145c218f2d065980b77b21036b3bd40ec2df6fd8))
* **sshd:** end SSH access when a person is disabled or removed ([540f5f2](https://github.com/Heliopsy/tix/commit/540f5f2f9be050b49e43c8106943160311a73359))
* **web:** bind browser requests to their origin and session ([8115bfe](https://github.com/Heliopsy/tix/commit/8115bfe4a98a2641120dfe39e5cb11343ed5b582))

## [0.71.3](https://github.com/Heliopsy/tix/compare/v0.71.2...v0.71.3) (2026-12-03)


### Bug Fixes

* name only the parents, copy sources and successors a caller may read ([7a30d4e](https://github.com/Heliopsy/tix/commit/7a30d4ebf64c6aa967efa14e687ad6e7bd7e04bb))

## [0.71.2](https://github.com/Heliopsy/tix/compare/v0.71.1...v0.71.2) (2026-12-03)


### Bug Fixes

* leave other projects' tasks out of events for a pinned subscriber ([e3360be](https://github.com/Heliopsy/tix/commit/e3360be6c7c5086e28fd7399bde562debca3378b))

## [0.71.1](https://github.com/Heliopsy/tix/compare/v0.71.0...v0.71.1) (2026-12-03)


### Bug Fixes

* name only the dependencies a caller may read on a task ([3d1d6a2](https://github.com/Heliopsy/tix/commit/3d1d6a25f1fe4a1ecee4db42cf15666fd77731bc))

## [0.71.0](https://github.com/Heliopsy/tix/compare/v0.70.0...v0.71.0) (2026-12-03)


### Features

* let a transition require the task's dependencies to be done ([3b97287](https://github.com/Heliopsy/tix/commit/3b972870d5ab0b0605df2c7dc6118e5fa4e1841b))
* say which dependencies are still open when a task is moved to done ([090e167](https://github.com/Heliopsy/tix/commit/090e167849529577cb48435d98555448b5403922))

## [0.70.0](https://github.com/Heliopsy/tix/compare/v0.69.0...v0.70.0) (2026-12-02)


### Features

* dependency graph around a task, over the API and as tix dep graph ([df5efca](https://github.com/Heliopsy/tix/commit/df5efca986c45d6a632b6ea8875db0e339764fd3))
* **dep:** list dependencies with the ref, title and status of the task waited for ([f9474ce](https://github.com/Heliopsy/tix/commit/f9474cef4dea6773f6f350824754a648b7fd7501))
* **store:** list the tasks waiting on a task ([dfeee3c](https://github.com/Heliopsy/tix/commit/dfeee3cf619f5dc6fbf9cda98be93729616cbab9))
* **web:** draw a task's dependency graph from the Dependencies heading ([b734976](https://github.com/Heliopsy/tix/commit/b7349762873c33d51e871ddf7b5d0ef6cc3547a5))


### Bug Fixes

* **service:** name tasks by reference in dependency and subtask refusals ([7b0a517](https://github.com/Heliopsy/tix/commit/7b0a5171733daca3ff10ea2d360cf798c01ffb3e))
* **store:** stop counting a finished or deleted task as waiting on its dependencies ([5a6fb56](https://github.com/Heliopsy/tix/commit/5a6fb56d99a2fb3ac1c1221127b953a0a8b8647a))

## [0.69.0](https://github.com/Heliopsy/tix/compare/v0.68.3...v0.69.0) (2026-11-25)


### Features

* **caldav:** serve tasks as VTODO over CalDAV, read only ([3ebb5d5](https://github.com/Heliopsy/tix/commit/3ebb5d5a92b77c694b1e8d327f01381c7d68e606))
* **caldav:** write tasks back over PUT and DELETE ([e64fce9](https://github.com/Heliopsy/tix/commit/e64fce96cb40c3c7c5ab88d545f1e0d12f70b74a))
* **ical:** read a client's VTODO back, with its dates and what tix keeps ([87fdf48](https://github.com/Heliopsy/tix/commit/87fdf482cf13730aaf2cf8837e96aee73bda036a))
* **store:** keep client UIDs, names and kept properties for CalDAV ([a12699a](https://github.com/Heliopsy/tix/commit/a12699aca036f6cd9acb5ee3a38c5f8c36859bb3))


### Bug Fixes

* **caldav:** hash a Basic password for tenant lookup only when it is shaped like a token ([903434e](https://github.com/Heliopsy/tix/commit/903434e12407e41df500972b1ca5dc58111ebdce))

## [0.68.3](https://github.com/Heliopsy/tix/compare/v0.68.2...v0.68.3) (2026-11-24)


### Documentation

* list the API examples in the README ([0e1d8d8](https://github.com/Heliopsy/tix/commit/0e1d8d8a6e519697490af96e58c8eb11737f3a56))

## [0.68.2](https://github.com/Heliopsy/tix/compare/v0.68.1...v0.68.2) (2026-11-24)


### Bug Fixes

* **auth:** report held-back refusal counts and keep the refusal log bounded ([2eae245](https://github.com/Heliopsy/tix/commit/2eae2451ddbb5ec50647ea053e12fa639472e2ee))
* **sso:** close the edges of native app sign-in ([d7f2db2](https://github.com/Heliopsy/tix/commit/d7f2db22522d76b23a816f088daa8d2529862e8a))

## [0.68.1](https://github.com/Heliopsy/tix/compare/v0.68.0...v0.68.1) (2026-11-23)


### Dependencies

* **deps:** bump playwright ([d8880e2](https://github.com/Heliopsy/tix/commit/d8880e2489efd8f94b903a7ea90ceda116a89d84))
* **deps:** bump the go-modules group across 1 directory with 13 updates ([92cfc1f](https://github.com/Heliopsy/tix/commit/92cfc1f9c9fc9da02f3489e0d3d82613a1b81b17))

## [0.68.0](https://github.com/Heliopsy/tix/compare/v0.67.0...v0.68.0) (2026-11-20)


### Features

* **sso:** sign in from a native app through the system browser ([e8f8e8a](https://github.com/Heliopsy/tix/commit/e8f8e8a63c57aa8b5ed4cc01576888d806d50085))

## [0.67.0](https://github.com/Heliopsy/tix/compare/v0.66.0...v0.67.0) (2026-11-19)


### Features

* **auth:** log why a credential was refused, and which client sent it ([107df94](https://github.com/Heliopsy/tix/commit/107df94b3e3d0362f17e0a889aaa092c7f78a760))

## [0.66.0](https://github.com/Heliopsy/tix/compare/v0.65.0...v0.66.0) (2026-11-19)


### Features

* **web:** one three dots task menu on every view ([aceb42b](https://github.com/Heliopsy/tix/commit/aceb42bd1607a11f87131d9f7862c28c4fff3b94))


### Bug Fixes

* **web:** say why the lane card's htmx attributes are safe to gosec ([bf6eb17](https://github.com/Heliopsy/tix/commit/bf6eb1711daac0ed3ae496b9997cee155557f188))

## [0.65.0](https://github.com/Heliopsy/tix/compare/v0.64.0...v0.65.0) (2026-11-19)


### Features

* single sign-on through SAML 2.0 identity providers ([9e855b8](https://github.com/Heliopsy/tix/commit/9e855b80990ded98f4230c166a18babbc8d7f442))
* **sso:** reread SAML IdP metadata on a schedule ([496479a](https://github.com/Heliopsy/tix/commit/496479ae4e50aa3d2c43c2701a457cb8f4f054ed))


### Bug Fixes

* **sso:** drop the summed capacity hint when merging IdP certificates ([ed590f6](https://github.com/Heliopsy/tix/commit/ed590f64fdf04cecc06b65bde648db49b1a5b0e6))
* **sso:** vet the IdP metadata URL before reading it ([e335916](https://github.com/Heliopsy/tix/commit/e3359165a4174c8edf8055d8f255bb250212acff))

## [0.64.0](https://github.com/Heliopsy/tix/compare/v0.63.0...v0.64.0) (2026-11-17)


### Features

* single sign-on per tenant with OIDC and GitHub ([#356](https://github.com/Heliopsy/tix/issues/356)) ([d451da2](https://github.com/Heliopsy/tix/commit/d451da2aab71623f0655ba94f37bb7f2081458ab))

## [0.63.0](https://github.com/Heliopsy/tix/compare/v0.62.0...v0.63.0) (2026-11-17)


### Features

* provision users and groups from an identity provider over SCIM 2.0 ([8d134c3](https://github.com/Heliopsy/tix/commit/8d134c3fa3dbc51b6a9d3b20e8e71f7112c98bf9))

## [0.62.0](https://github.com/Heliopsy/tix/compare/v0.61.0...v0.62.0) (2026-11-14)


### Features

* a token can require a claim before it changes a task ([1dd77ee](https://github.com/Heliopsy/tix/commit/1dd77eeedbddd481840637c9541fee6861832ebb))


### Bug Fixes

* **i18n:** mark the token claim strings as interface text for gosec ([fe4d69e](https://github.com/Heliopsy/tix/commit/fe4d69ec4cb4ec86357086354c65e09ddc1eceb3))

## [0.61.0](https://github.com/Heliopsy/tix/compare/v0.60.0...v0.61.0) (2026-11-14)


### Features

* a tenant can carry an icon, shown wherever tenants are switched ([6a09c0f](https://github.com/Heliopsy/tix/commit/6a09c0fb8874604959c4fc092fbc15aca003b40a))


### Bug Fixes

* read the tenant icon membership through membershipsOf, cover it in the matrix ([5ee2fb9](https://github.com/Heliopsy/tix/commit/5ee2fb9113a8ba31020b27e786797705d4bf5b00))

## [0.60.0](https://github.com/Heliopsy/tix/compare/v0.59.0...v0.60.0) (2026-11-13)


### Features

* **api:** answer the task listing's tally when asked ([79b2cec](https://github.com/Heliopsy/tix/commit/79b2cec503a4ebd48580bd7f19c6ef5231cb1943))
* **auth:** renew a session on use, up to a maximum lifetime ([40b3602](https://github.com/Heliopsy/tix/commit/40b360252e8dd4375aa2f83c25b6fe6e42f637c2))
* **i18n:** French catalog for the web, worded after the app ([af75a49](https://github.com/Heliopsy/tix/commit/af75a49b68761b7bef2ed4f774ddad7429825539))
* **i18n:** German and French text for the diagnostics section ([f106fac](https://github.com/Heliopsy/tix/commit/f106facb0d944cd7781c5781f6993317c8ce17ad))
* **i18n:** German catalog for the web, worded after the app ([3fd64a9](https://github.com/Heliopsy/tix/commit/3fd64a991eb77c2db30c182111bd7560c747a1b4))
* **service:** list the inbox by kind ([2f64bdd](https://github.com/Heliopsy/tix/commit/2f64bdd57eab599353bb2ff2cb9f1a447be2ef82))
* **web:** a Live events screen that follows the tenant's event stream ([066ae1e](https://github.com/Heliopsy/tix/commit/066ae1e58060b974384014d8d8f59c639b13d38d))
* **web:** copy diagnostics for a bug report from the release screen ([902382f](https://github.com/Heliopsy/tix/commit/902382fc14cb1384ad6df5f47b866897732c11db))
* **web:** inbox by day, kind chips, a summary card and Stop on each item ([7649029](https://github.com/Heliopsy/tix/commit/7649029ca0ed9205e43970f47b9dd8a26c045c39))
* **web:** install the web interface as an app, with launcher shortcuts and a share target ([7adf54b](https://github.com/Heliopsy/tix/commit/7adf54bb3c19880853c4543b50be2e29ce5b9a8a))
* **web:** offer Deutsch and Français, keep Bulgarian complete and the others above 95% ([8f5c074](https://github.com/Heliopsy/tix/commit/8f5c074ee0b9ca4b90a8439d2455041bf18740bf))
* **web:** offer Undo after completing or snoozing from the list ([134ab78](https://github.com/Heliopsy/tix/commit/134ab782a4eb142db8c4575f12e4705f1b997d1b))
* **web:** one keyboard table with the app: go-to chords, task keys and an Off scheme ([9cdbff3](https://github.com/Heliopsy/tix/commit/9cdbff319f555137179f4701edd801401309ca51))
* **web:** open a task in a resizable panel beside the list ([5a8c0c0](https://github.com/Heliopsy/tix/commit/5a8c0c078aa58c3069bf86143628f8e0552dc363))
* **web:** palette creates from templates, switches tenant, picks a scheme and acts on the open task ([94f570d](https://github.com/Heliopsy/tix/commit/94f570d81024ad25ff1f31eb3d98942a9a74485e))
* **web:** quick add completes #tag, [@handle](https://github.com/handle) and +project, adds another and pastes ([bd69574](https://github.com/Heliopsy/tix/commit/bd69574a1eb95b5d69c15381ab82f92972e8d9af))
* **web:** row actions menu, assign to me, due date on lane cards and undo for every quick action ([85ae13a](https://github.com/Heliopsy/tix/commit/85ae13a530f49957d650c592b68dda0824273a8c))
* **web:** settings search, where each setting is kept, start screen, reduce motion and browser notifications ([0c4f62c](https://github.com/Heliopsy/tix/commit/0c4f62ca92f759dc4d4bdb2832cc582dadd740b8))
* **web:** show the live connection state in the shell, with its details ([2743c89](https://github.com/Heliopsy/tix/commit/2743c89b71c4deac7c3be7f50cade3f30a4ba0ef))
* **web:** swipe a task row on a touch screen to complete or snooze it ([5df86e5](https://github.com/Heliopsy/tix/commit/5df86e5638d9eb1458d9dddada7fd3b03f1a4a99))


### Bug Fixes

* **i18n:** cover the new web strings in German and French ([3fc77a3](https://github.com/Heliopsy/tix/commit/3fc77a353dc5508c1ad39e4cec405e9355cdab5d))
* **i18n:** follow session renewal and the task panel in German and French ([3b9c409](https://github.com/Heliopsy/tix/commit/3b9c409726de275ae474dc409595d93cd2624cb7))
* **i18n:** follow the Manage group and waiting-on keys in German and French ([0a4f890](https://github.com/Heliopsy/tix/commit/0a4f8902e6096504df54349948ea7bc0033dec6b))
* **i18n:** mark the diagnostics catalog as interface text for gosec ([dd2c831](https://github.com/Heliopsy/tix/commit/dd2c831861e49476f8b167f9910151d1c5a3f95a))
* **i18n:** mark the live status catalog as interface text for gosec ([7500991](https://github.com/Heliopsy/tix/commit/7500991f58136c21e35ed80f1a838fd3bb214804))
* **web:** file Live events under Manage and let its cells wrap ([d995fda](https://github.com/Heliopsy/tix/commit/d995fda265f2952456a63168dec0e0c42b3dc8d5))
* **web:** give the live events table the standard row states ([dd617d5](https://github.com/Heliopsy/tix/commit/dd617d5fd772f042464803a1e7267bf98ad29875))
* **web:** give the quick add box back its room on a phone ([e15884c](https://github.com/Heliopsy/tix/commit/e15884ce6e15e7dd39beffe78279118e182d9d25))
* **web:** keep quick add from the clipboard in the shared key table, and follow the new key labels in German and French ([89569f1](https://github.com/Heliopsy/tix/commit/89569f19780329d4530558818b5b65a794d79af9))
* **web:** keep the quick add row on one line on a phone and a tablet ([c9a972c](https://github.com/Heliopsy/tix/commit/c9a972c5f6aee3731e633639a576a3f901083e46))
* **web:** label the live event link Show, since the inbox already owns Open in Bulgarian ([eba81f3](https://github.com/Heliopsy/tix/commit/eba81f3a573cd1c67d8afcf40fb2425ec898d357))
* **web:** tell the row menu's current status apart from the status column ([07805d7](https://github.com/Heliopsy/tix/commit/07805d73592dae2aab62ba16398ad3137913dbda))
* **web:** wrap a long tag inside the row menu's chips ([9f8908c](https://github.com/Heliopsy/tix/commit/9f8908c910813ddd39f07de8137ab500eb8a8b95))


### Dependencies

* **lint:** keep misspell off the German and French catalogs ([8521507](https://github.com/Heliopsy/tix/commit/8521507e1477625a254510cb279b8150cc31a099))

## [0.59.0](https://github.com/Heliopsy/tix/compare/v0.58.0...v0.59.0) (2026-11-12)


### Features

* **api:** report the release check and bundled changelog at GET /release ([49081ec](https://github.com/Heliopsy/tix/commit/49081ec1fa319d235e6d5ba9ab015652fb50c562))
* **claim:** claim and start in one call, finish releases the lease, honest mv --dry-run ([47caa9f](https://github.com/Heliopsy/tix/commit/47caa9f55b39b38ba0cde6e05877c786bb17c32f))
* **web:** call the folded group Manage and give Templates a main entry ([e386c85](https://github.com/Heliopsy/tix/commit/e386c85c67ec94cc4799e77c23245a86ab184495))
* **web:** count each project's open tasks on the projects screen ([3388a50](https://github.com/Heliopsy/tix/commit/3388a505fc845f0b150a8e5bb39b56dd593d0950))
* **web:** narrow Activity to a time window and an action ([1747fc3](https://github.com/Heliopsy/tix/commit/1747fc3740889f7063fab673915f32c6e918891a))

## [0.58.0](https://github.com/Heliopsy/tix/compare/v0.57.0...v0.58.0) (2026-11-11)


### Features

* **service:** configurable session lifetime, idle timeout and keep me signed in ([3219ce5](https://github.com/Heliopsy/tix/commit/3219ce5c3ec971a9d9bb5309295208437b5b1797))
* **web:** keep me signed in on sign-in and session settings on every surface ([5acd5c9](https://github.com/Heliopsy/tix/commit/5acd5c9870bf77d97369b7a53508f65306e9d33b))

## [0.57.0](https://github.com/Heliopsy/tix/compare/v0.56.1...v0.57.0) (2026-11-11)


### Features

* **cli:** tix task move and bulk move-project ([e9f4033](https://github.com/Heliopsy/tix/commit/e9f403330bfcbc600afd493b5299f62904f36bd0))
* copy an audit entry as JSON from the web UI and the TUI ([6c940de](https://github.com/Heliopsy/tix/commit/6c940de9417031adce89124f5f175088ccc33425))
* emoji reactions on comments ([45a41a3](https://github.com/Heliopsy/tix/commit/45a41a3e6610a09450ced7e3defad76737afe414))
* **service:** move a task to another project, keeping its old reference ([dc8fb9d](https://github.com/Heliopsy/tix/commit/dc8fb9d8e63f335daca1f60b2a8033ea4acbe626))
* **tui:** d moves the selected task to another project ([586f811](https://github.com/Heliopsy/tix/commit/586f811f899ae005d9a4b995c3e7278ced66b425))
* **web:** link a task history row's channel to that token's activity ([195b86f](https://github.com/Heliopsy/tix/commit/195b86f9c3e57cb1faa7e2b9882cf27cfba9a2c3))
* **web:** Move to on the task screen and in the bulk bar ([b378c4c](https://github.com/Heliopsy/tix/commit/b378c4c43c3cfb0a1779147a924e3847d272d9d7))
* **web:** show the token a sync run was started with beside who ran it ([bab9e05](https://github.com/Heliopsy/tix/commit/bab9e051027c33f286434f1354e51715a8611746))


### Bug Fixes

* **web:** draw the blocked state in red, board column headings included ([10a3234](https://github.com/Heliopsy/tix/commit/10a3234f16f1ca34d016635d17cc54e8506c13ea))
* **web:** name the token an import or sync ran with instead of printing EXTRA ([4645824](https://github.com/Heliopsy/tix/commit/464582415690e55823b7a7a8bdb7a0f2e48401e4))
* **web:** say waiting on other tasks for dependency waits and stop paging board columns ([#319](https://github.com/Heliopsy/tix/issues/319)) ([b75d2fa](https://github.com/Heliopsy/tix/commit/b75d2fa9450f3c4595fc854871f1516d1e35af02))


### Dependencies

* go 1.27.4 for GO-2026-6859 in net/http ([f7ffe6d](https://github.com/Heliopsy/tix/commit/f7ffe6ddec8621d77f9fa4aa33cd4dc44ef60f6e))

## [0.56.1](https://github.com/Heliopsy/tix/compare/v0.56.0...v0.56.1) (2026-11-10)


### Bug Fixes

* **sshd:** tell a throttled connection why instead of failing its key ([bbdd6d4](https://github.com/Heliopsy/tix/commit/bbdd6d4f0df351c8a20354ec94f589241ed05fb9))

## [0.56.0](https://github.com/Heliopsy/tix/compare/v0.55.0...v0.56.0) (2026-11-10)


### Features

* **cli:** tenant artifact limits, tix artifact limits and serve flags for them ([c6d58a4](https://github.com/Heliopsy/tix/commit/c6d58a4030119456dd6c868371f461f75b192c27))
* **service:** configurable artifact size and type limits, tightened per tenant ([8c72a26](https://github.com/Heliopsy/tix/commit/8c72a266a2addfab5d81689a96ac80fd579ef95a))
* **tui:** show and edit the tenant's artifact limits ([6f2f49f](https://github.com/Heliopsy/tix/commit/6f2f49f909d29c0533ccbeabb19f21abedf68918))
* **web:** attach artifact files within the limits and download them as attachments ([953af40](https://github.com/Heliopsy/tix/commit/953af408936573d4968342f7ee5d0610586cd3f1))
* **web:** reload an open tab into a new release when it is safe ([1bd9879](https://github.com/Heliopsy/tix/commit/1bd98791704f723ea05796676a42ad9dc4649a52))

## [0.55.0](https://github.com/Heliopsy/tix/compare/v0.54.0...v0.55.0) (2026-11-10)


### Features

* **service:** give a new tenant its Default project with an icon and colour ([62bc7f2](https://github.com/Heliopsy/tix/commit/62bc7f206e73a09c2b61369d46c9e403e3731208))
* **web:** a compact header on the task screens ([#300](https://github.com/Heliopsy/tix/issues/300)) ([26e7b4b](https://github.com/Heliopsy/tix/commit/26e7b4b1c6828bc1459714535cbd0b6f06219018))

## [0.54.0](https://github.com/Heliopsy/tix/compare/v0.53.0...v0.54.0) (2026-11-09)


### Features

* **query:** read [@handle](https://github.com/handle) as an assignee term ([54fe936](https://github.com/Heliopsy/tix/commit/54fe936a12a048829c02318bcea4829354e30879))
* **web:** make row selection a mode so the done circle is the only tick by default ([c4f7c54](https://github.com/Heliopsy/tix/commit/c4f7c54ed44cff5e958a5d94245e5a9edb281383))
* **web:** one compact filter toolbar with chips, pickers and suggestions on the task screens ([9c7b0ea](https://github.com/Heliopsy/tix/commit/9c7b0eaf1b18699b875c3da60f3d065553a36756))
* **web:** put the Select toggle in the filter toolbar and keep select mode through a filter ([d9cea16](https://github.com/Heliopsy/tix/commit/d9cea1635a3c12bf4c7872777e423d92d73e55ac))


### Bug Fixes

* **loadtest:** stop the seed workers copying the pool while it grows ([d8825eb](https://github.com/Heliopsy/tix/commit/d8825eb393d4f975ea8210808010fe96fbd40529))
* **web:** keep the Bulgarian toolbar to two rows on a phone; lint the spec ([f72ffc8](https://github.com/Heliopsy/tix/commit/f72ffc8d17fa87a66b9ebb39035b3e93e2a7a06f))
* **web:** point the hidden projects notice at the More menu, larger chip targets on touch ([2eb7ba4](https://github.com/Heliopsy/tix/commit/2eb7ba4ddc2770a543040006bd8d15f00550bd82))
* **web:** settle the toolbar's CI findings: row count, view tip on a phone, suggestion rows, lint ([0ac169b](https://github.com/Heliopsy/tix/commit/0ac169bf0a5bbc5b554dbd348e575995ccb7eeb9))

## [0.53.0](https://github.com/Heliopsy/tix/compare/v0.52.1...v0.53.0) (2026-11-09)


### Features

* **cmd:** list one page of tasks by number with tix task ls --page ([a0d219a](https://github.com/Heliopsy/tix/commit/a0d219a7198cd7bf49f1889c03be332ed35a39f1))
* **service:** count a task listing and start it at a page number ([1b8363d](https://github.com/Heliopsy/tix/commit/1b8363d65386d4b6d7bd337daf52d7aae4e4fda6))
* **tui:** say which page of a long project the board holds and page it with pgdown and pgup ([b52c1dd](https://github.com/Heliopsy/tix/commit/b52c1dde791ce37653af7a30f108ff63d41c2ced))
* **web:** number the pager, say how many pages there are and jump to one ([710d4ef](https://github.com/Heliopsy/tix/commit/710d4efae14665610f0820dc3afb909f46e30aa9))
* **workflows:** ship twelve built-in workflow templates ([0e8ea6a](https://github.com/Heliopsy/tix/commit/0e8ea6af85fc913b526ccd116c424de94aaddc14))


### Bug Fixes

* **auth:** bound concurrent argon2id hashing by memory and refuse when busy ([#295](https://github.com/Heliopsy/tix/issues/295)) ([7589509](https://github.com/Heliopsy/tix/commit/758950958d9007c3e63c4c23d1141e1868368d71))
* **cli:** give an invite's absolute link over SSH when the public address is set ([585ffc2](https://github.com/Heliopsy/tix/commit/585ffc26267da30e8b609c5f2ad8410891fa0135))
* **cli:** read --password - from standard input on user and tenant user commands ([df262c9](https://github.com/Heliopsy/tix/commit/df262c96e3dba3aafd1dbfe639f061d34708de50))
* **httpapi:** give the logged tenant holder a context key of its own ([d2938ce](https://github.com/Heliopsy/tix/commit/d2938ce82a1efc30452a22190667d2e2aa37e011))
* **httpapi:** log the tenant a request was served in ([f904ea5](https://github.com/Heliopsy/tix/commit/f904ea5d851ae1c9dd6bc78ec0e10f3bcd0f3edb))
* keep task numbering ahead of imported tasks ([29cf92f](https://github.com/Heliopsy/tix/commit/29cf92f24a8bb71e5b9d0045b6f225554ef769d0))
* stop the overdue badge parsing every task's markdown, and set GOMEMLIMIT from the container ([#289](https://github.com/Heliopsy/tix/issues/289)) ([d7771f9](https://github.com/Heliopsy/tix/commit/d7771f9d062163eb0f28a2acd6b8f4d08992e209))
* **web:** close an open (i) tip on a press outside it, Escape or another tip ([ad61f04](https://github.com/Heliopsy/tix/commit/ad61f0402c8c57da6555fab25757af311384a361))
* **web:** draw the tenant switcher with a switch icon, not the house ([e3f99f9](https://github.com/Heliopsy/tix/commit/e3f99f9e195cefd695058df8743cead292948b6c))


### Dependencies

* **api:** regenerate the OpenAPI document for the template listing's page fields ([8dd8241](https://github.com/Heliopsy/tix/commit/8dd8241f58fcb4da2888f380cad1510bf82a00b2))

## [0.52.1](https://github.com/Heliopsy/tix/compare/v0.52.0...v0.52.1) (2026-11-09)


### Bug Fixes

* **httpapi:** log a request the client abandoned as 499, not 500 ([2cfce72](https://github.com/Heliopsy/tix/commit/2cfce72e2d90ebdfcde3ccc3b09f6df247862b93))

## [0.52.0](https://github.com/Heliopsy/tix/compare/v0.51.0...v0.52.0) (2026-11-09)


### Features

* **view:** arrange lanes grouped by assignee, priority, tag or due ([2f28862](https://github.com/Heliopsy/tix/commit/2f288623e226373aaee61102a0a2643db4207826))
* **web:** group lanes by assignee, priority, tag or due ([c494ef1](https://github.com/Heliopsy/tix/commit/c494ef189299e04777960034033c629da2c25d49))


### Bug Fixes

* **web:** clip a long lane name with an ellipsis instead of breaking it ([27e27f1](https://github.com/Heliopsy/tix/commit/27e27f18c8f5fdb0afe501632f28ea4cde3e8926))
* **web:** keep a lane heading's name and count whole ([3331081](https://github.com/Heliopsy/tix/commit/3331081bc0922e6ab449678dab8f597afb7c8cf6))
* **web:** let a task property label fit its column instead of spilling ([fba6e94](https://github.com/Heliopsy/tix/commit/fba6e94c043887f857ffc6471d9609b18cc9ca72))

## [0.51.0](https://github.com/Heliopsy/tix/compare/v0.50.0...v0.51.0) (2026-11-09)


### Features

* **account:** list and revoke your own sessions ([e3036cd](https://github.com/Heliopsy/tix/commit/e3036cd2b642a6dfaac723842b98ef9eee5f95b3))
* **api:** accept an Idempotency-Key on writes so a retry replays the first answer ([265f444](https://github.com/Heliopsy/tix/commit/265f4448d00d0be5e1e0daaad08adee74c9eb4f6))
* **api:** long-poll the event log over plain HTTP ([84305d3](https://github.com/Heliopsy/tix/commit/84305d33c0f9fafa9a1e1a18a4f2b8bc63433c45))
* **embedded:** choose the journal mode and checkpoint at stop ([fe6aed2](https://github.com/Heliopsy/tix/commit/fe6aed29572eb0ddfc157a4f1a15bc9704838c6d))
* purge one task from the trash for good ([19c76f3](https://github.com/Heliopsy/tix/commit/19c76f3371a5df08290aa1b1c2b38c573f7ef935))
* **server:** server.public_url gives tasks a web_url and links a public address ([818a293](https://github.com/Heliopsy/tix/commit/818a2933a303cc660a8a8cc84ccdda41320d3146))
* **service:** tenant and resolved theme on whoami for every credential ([9df1862](https://github.com/Heliopsy/tix/commit/9df18621e1758151e8db3c4e6f032dc113925f4b))
* **ssh:** run tix task link over ssh, from the task's web_url ([3eb967f](https://github.com/Heliopsy/tix/commit/3eb967f4eb4af43de1a4e1b9d87c8be7e2045cd0))
* **store:** open SQLite in delete journal mode on request ([04f7045](https://github.com/Heliopsy/tix/commit/04f7045af9c5d4fb82f16bfbea6f79dff86016f9))
* **tui:** share a task to the terminal clipboard with ^ ([3128503](https://github.com/Heliopsy/tix/commit/3128503d6a1ace2485c6652eeb60b488cb558751))
* **web:** add an OLED colour scheme and System, OLED when dark ([1fda2ea](https://github.com/Heliopsy/tix/commit/1fda2eaf778526b788d5cd4fc4d8927477604a70))
* **webhook:** ping one endpoint with a signed test delivery ([72e87d4](https://github.com/Heliopsy/tix/commit/72e87d405c467cd71036cc0e33a85839d6a15c0b))
* **web:** list, board and lanes on the project page, with the filter kept across views ([2cdf666](https://github.com/Heliopsy/tix/commit/2cdf666db4158358f4221c5bfe9dda63361ee838))
* **web:** share a task from its screen and a lane card, and print its link with tix task link ([53f75de](https://github.com/Heliopsy/tix/commit/53f75de520f8712dbbb7ba03f53de109caca80fe))
* **web:** tabs on the Connect an agent screen ([8bc3e2b](https://github.com/Heliopsy/tix/commit/8bc3e2b84974e4da2e805243b1c33466732f3bc8))


### Bug Fixes

* **config:** read the themes block from the configuration file ([f1baec4](https://github.com/Heliopsy/tix/commit/f1baec4b83b58907abb188aa4d7412f2e5916c21))
* **connect:** build the service with the configured themes ([0ed40af](https://github.com/Heliopsy/tix/commit/0ed40af2b815d39b579087bbcad5ee067434e5a9))
* **i18n:** mark the session strings as interface text for gosec ([4b7fa92](https://github.com/Heliopsy/tix/commit/4b7fa92696658b62ec93bbd650fb263453d705ac))
* leave people removed from a tenant out of its user listings ([3e07e07](https://github.com/Heliopsy/tix/commit/3e07e07ba93951edc59f1e4ab50989612ec3851d))
* report how many tasks a project deletion removed ([9aa7659](https://github.com/Heliopsy/tix/commit/9aa7659f895d0641dad34ab25c643d8be6e087c2))
* **webhook:** return a generated signing secret over HTTP ([7df0722](https://github.com/Heliopsy/tix/commit/7df07229c5b137bbd803522eb9f64cb59e41c4f3))
* **web:** keep list and table words whole, and follow the scroll in the settings navigation ([#275](https://github.com/Heliopsy/tix/issues/275)) ([10ec5bb](https://github.com/Heliopsy/tix/commit/10ec5bb76ea0874af68c8d226749b654623da0ec))

## [0.50.0](https://github.com/Heliopsy/tix/compare/v0.49.0...v0.50.0) (2026-11-08)


### Features

* **token:** rotate an API token with an optional grace window ([bb66093](https://github.com/Heliopsy/tix/commit/bb660931425ff5440c3e9e244eb80d7690a45504))

## [0.49.0](https://github.com/Heliopsy/tix/compare/v0.48.0...v0.49.0) (2026-11-08)


### Features

* **embedded:** a C ABI for dart:ffi ([6191dbd](https://github.com/Heliopsy/tix/commit/6191dbd6b9bb8d1653b9bf56d1ddb7c0a7c04451))
* **embedded:** run tix inside another process ([72296a8](https://github.com/Heliopsy/tix/commit/72296a8350da1a9993d9345a7bbd4b0b1c838d8a))


### Bug Fixes

* **embedded:** point the macOS build at the SDK and list the docs page ([b66e8b4](https://github.com/Heliopsy/tix/commit/b66e8b4456251a2086d50e07514f30b724d51d72))
* **store:** let PostgreSQL migrations reach every tenant's rows ([1c72f0e](https://github.com/Heliopsy/tix/commit/1c72f0e6d593ee2ab3948cefa2385385556dfc70))


### Dependencies

* **embedded:** generate the library's licence notices ([c7a94b8](https://github.com/Heliopsy/tix/commit/c7a94b8ea75e73d15d5107ce275b98143805d413))

## [0.48.0](https://github.com/Heliopsy/tix/compare/v0.47.0...v0.48.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **security:** on tix serve a sync source whose url reaches a loopback, link-local or private address is refused, when saved for a literal address or localhost and at connect time otherwise. Allow the tracker with server.egress_allow (TIX_SERVER_EGRESS_ALLOW), for example [jira.internal, 10.20.0.15/32], or set server.egress_allow_private: true when every tenant is trusted with the network. Webhooks and channels gain 0.0.0.0/8, 240.0.0.0/4, fec0::/10, 6to4 and Teredo in their refused set. See docs/migrating.md, "Trackers on an internal network".

### Features

* **cli:** one context per tenant with tix login --tenant ([1cc2383](https://github.com/Heliopsy/tix/commit/1cc2383bb8d90cc6a2e8ff4836dd759c0964b093))
* enrol one SSH key in every tenant with --all-tenants ([6400398](https://github.com/Heliopsy/tix/commit/6400398ca1541d21a54c970c3fd467918f9ffeee))
* **ssh:** point the hosted transfer view at the ssh commands ([88653ec](https://github.com/Heliopsy/tix/commit/88653ecb062b3e54c92d7fb0f0bb4d75dc318c78))
* **ssh:** run tix commands over the ssh listener ([3e1a1c9](https://github.com/Heliopsy/tix/commit/3e1a1c961454d7aa867c129d249f998e2bc991ab))
* **tui:** add a transfer view for imports and exports ([488d1bb](https://github.com/Heliopsy/tix/commit/488d1bbccca7849ceee73a5c2c3c8b3a1f705b2d))
* **tui:** list memberships in the tenant view and switch to one ([052e5bc](https://github.com/Heliopsy/tix/commit/052e5bcc4933022d987504b7ca7668ac0c4e7064))
* **tui:** manage your tokens, ssh keys and second factor from an account screen ([c715b06](https://github.com/Heliopsy/tix/commit/c715b06977f362d270cd703ed4298d72bb245151))
* **tui:** server view and global admin view ([e5f7265](https://github.com/Heliopsy/tix/commit/e5f7265e902ad51798774635c6b1cc353831335c))
* **tui:** webhooks, external sync and retention on an integrations view ([ea6f1e2](https://github.com/Heliopsy/tix/commit/ea6f1e2790483f09f100165e545f8b81d2523a87))
* **web:** close the browser parity gaps for whoami, actors, subtask trees and credentials ([3d80822](https://github.com/Heliopsy/tix/commit/3d80822d057c691d9d308924378cc033678843fb))
* **web:** show the account's email and memberships on the Profile section ([793010a](https://github.com/Heliopsy/tix/commit/793010a9922a367eebef5d2e69391767b909e4ce))


### Bug Fixes

* **security:** hold every tenant-supplied url to one egress guard ([bba4ac5](https://github.com/Heliopsy/tix/commit/bba4ac5632b137bb5d6a4c47ef153acb02b33062))
* **service:** don't refuse an unchanged forced password change for a two-tenant person ([d8b198a](https://github.com/Heliopsy/tix/commit/d8b198ad5f9f44a6ee5046e52bcfe14dda8ab336))
* **service:** list memberships to a person's account:read token ([20ee722](https://github.com/Heliopsy/tix/commit/20ee722231dba88f02c5c15bb5c5ebc89705954d))
* **service:** read and write a person's name in a tenant on their actor ([44a87d1](https://github.com/Heliopsy/tix/commit/44a87d1a4726994d7195a4b384509e64c6262b35))
* **service:** spool exports outside the read transaction and cap them per tenant ([844c1e7](https://github.com/Heliopsy/tix/commit/844c1e74b0aa23464070977aa13d822f921dd813))
* **ssh:** per-channel state, stall and standing watchdogs, byte-exact streams ([ce46ff2](https://github.com/Heliopsy/tix/commit/ce46ff2b7a507dcb4423d0e191551f1e1b6ea586))
* **ssh:** stop a command at its timeout and survive a panic in one ([3e46caa](https://github.com/Heliopsy/tix/commit/3e46caaa1d6fe7b9fd9ed02d59af6ae1e046d7e6))
* **tui:** name why a transfer path failed before the path itself ([7d6f298](https://github.com/Heliopsy/tix/commit/7d6f2987ab6a3ecc01a3ff678dcbfe8457bf5c5e))
* **web:** send only what changed from the user Manage dialog ([0b817d8](https://github.com/Heliopsy/tix/commit/0b817d8481a61d1fd7b1a2a70ede69cac13d17dd))

## [0.47.0](https://github.com/Heliopsy/tix/compare/v0.46.1...v0.47.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **security:** tix serve refuses a sync file or mapping_path unless sync.file_root is set and the file sits in the tenant's directory, and ignores TIX_SYNC_<SOURCE>_* for sources sync.env_sources does not bind. Environment credentials are no longer sent to a url stored on the source, on any surface. See "Server files and the server's environment" in docs/migrating.md for the upgrade steps.

### Features

* let a global admin mark a domain shared ([39f33fc](https://github.com/Heliopsy/tix/commit/39f33fc34b6da9d81c504c2e3544d8fd41bb95d9))
* **store:** shared domains and how each session was minted ([b985364](https://github.com/Heliopsy/tix/commit/b9853646907cef6782e6eb72fb3d07f793b16911))
* switch tenant on a shared host, with memberships on whoami ([b148e81](https://github.com/Heliopsy/tix/commit/b148e81f46a7d9ff27498a1ca16cba113c5f88dc))
* **tui:** administer people from the terminal ([#238](https://github.com/Heliopsy/tix/issues/238)) ([db271f4](https://github.com/Heliopsy/tix/commit/db271f42452c32d652390e124d0e15ca71c8487d))


### Bug Fixes

* **security:** confine sync server paths and bind environment credentials ([0b5802f](https://github.com/Heliopsy/tix/commit/0b5802f2ab2087d905aa350ecfb179959df2a00e))
* **store:** mark the credential lookup names as not credentials for gosec ([81031be](https://github.com/Heliopsy/tix/commit/81031be6cb5f7ce91fd9a6548f516daa929f817d))

## [0.46.1](https://github.com/Heliopsy/tix/compare/v0.46.0...v0.46.1) (2026-11-07)


### Bug Fixes

* **cli:** exit 4 on tenant create and user invite says what it means now ([854abc0](https://github.com/Heliopsy/tix/commit/854abc0b43adb816501e7a95d9e59152fcf2a7da))

## [0.46.0](https://github.com/Heliopsy/tix/compare/v0.45.0...v0.46.0) (2026-11-07)


### Features

* keep a history of every change to an account ([b289280](https://github.com/Heliopsy/tix/commit/b2892804a20b0c069c55ba91f74b022a7fa1079f))
* one account in several tenants, with the account kept by its owner ([2371c6b](https://github.com/Heliopsy/tix/commit/2371c6bfd19dc2cf8e523b299c7188ebd806fcb0))
* **server:** give task imports their own body limit, server.max_import_bytes ([5f94ccb](https://github.com/Heliopsy/tix/commit/5f94ccb0f32f78ebce897e42c1a612f519538579))
* **store:** link each user actor to its account ([b1781a2](https://github.com/Heliopsy/tix/commit/b1781a297791076de3ea9c00a708895492a7b49f))
* **store:** name new migrations by UTC timestamp ([72cb2b5](https://github.com/Heliopsy/tix/commit/72cb2b55d1a1d6404503c01f4ea42cd2cbcb9290))
* **web:** a help button on every screen that opens its docs section ([ef1b59b](https://github.com/Heliopsy/tix/commit/ef1b59b06f66cad5aa27970ad3d7370b3b170078))
* **web:** put a task's comments, history and artifacts on tabs ([5f1df95](https://github.com/Heliopsy/tix/commit/5f1df957007ad943b61725b94a33bca2b11dda9c))


### Bug Fixes

* clear four gosec findings in the import and sync code instead of suppressing them ([13a340b](https://github.com/Heliopsy/tix/commit/13a340bd7d3c8e07edf1487873509e706715a3cd))
* **cmd:** draw tix tenant user ls as columns, not the user struct ([b5f89fa](https://github.com/Heliopsy/tix/commit/b5f89fa32c7e7d423f3730153e7cb2980099e858))
* **release:** restore the 0.45.0 changelog and refuse release file edits outside release-please ([c8faaad](https://github.com/Heliopsy/tix/commit/c8faaad4435b7884afe21c231db8222d3a52cb74))
* **web:** keep the not-live notice from pushing the page down when it appears ([1375815](https://github.com/Heliopsy/tix/commit/137581562b3169c2ac0799857a6bec802472fa7b))
* **web:** keep the task panel's due hint whole in its narrow column ([fc31108](https://github.com/Heliopsy/tix/commit/fc311087ae7ed5fbdbf8bf34a468af7b09f66ecb))
* **web:** write the Raw dialog's times in the reader's date format ([69fd6a5](https://github.com/Heliopsy/tix/commit/69fd6a533f1d71184e559ddc0ba5797c0824b3a2))

## [0.45.0](https://github.com/Heliopsy/tix/compare/v0.44.0...v0.45.0) (2026-11-07)


### Features

* **audit:** record the access channel of every change ([b0edb53](https://github.com/Heliopsy/tix/commit/b0edb53b10f86ca5136e2c4736f38d3cf3ff3f70))
* **cli:** tix sync source set uploads the mapping and credentials ([782c263](https://github.com/Heliopsy/tix/commit/782c263ff4560cf806b7283a1f0736bb0ca7f0a3))
* date format and timezone per tenant and per person ([24a7486](https://github.com/Heliopsy/tix/commit/24a74863330de6d7d11a24633b30c4c8e0441d6c))
* export a project's tasks as CSV, JSON, NDJSON or Markdown ([9a34628](https://github.com/Heliopsy/tix/commit/9a34628b0bb08567db88d2614b24e38a16c1542f))
* import tasks into a project from CSV, JSON, NDJSON or a pasted list ([7ee99f4](https://github.com/Heliopsy/tix/commit/7ee99f4c4d9ecd90318d2627f579dd7ca83845b4))
* **sync:** add a users section to the mapping for assignees ([4e90491](https://github.com/Heliopsy/tix/commit/4e9049184c73293cba6cbab887687a2c512f1d2f))
* **sync:** match imported assignees to tix users ([993fb84](https://github.com/Heliopsy/tix/commit/993fb84a84292e90e47763143c20f2b769f5f002))
* **sync:** ship a default OpenProject mapping ([5076503](https://github.com/Heliopsy/tix/commit/50765031f1b3d06afce8a9c92a644bdf9a2f00b3))
* **sync:** store the mapping and sealed credentials on the source ([c0c668d](https://github.com/Heliopsy/tix/commit/c0c668d31ee362f1a5ebbc10e128b032d7f0798d))
* **taskio:** read task rows from csv, json and ndjson sources ([25fa391](https://github.com/Heliopsy/tix/commit/25fa391e4236d5f0d2de04b8027a7e14782e81c7))
* **tenants:** ask generated first-admin passwords to be changed at first sign-in ([7aaa945](https://github.com/Heliopsy/tix/commit/7aaa945ded424d7a634d1ca08ecbe92c5b585fe3))
* **tui:** draw dates in the account's format, over SSH too ([3d65b9a](https://github.com/Heliopsy/tix/commit/3d65b9a001291864d5fa11fa9ac5b027430f6443))
* **users:** invite links and a required password change at first sign-in ([ab690cc](https://github.com/Heliopsy/tix/commit/ab690ccf08ffcc489428aea4f0ebb815f43d4120))
* **web:** keep date preferences with the account, show every timestamp in full on hover ([d38d8a5](https://github.com/Heliopsy/tix/commit/d38d8a558a366a5e34a47ce315e007f64f5bf010))
* **web:** list the access channel in the raw entry dialog ([ce5bb06](https://github.com/Heliopsy/tix/commit/ce5bb06d55d29622d900efc1bd30e735ec293d4f))
* **web:** say sync runs on the server and take the mapping and credentials in the source dialog ([ef978cd](https://github.com/Heliopsy/tix/commit/ef978cd5783a70f0a292df0da0352b68ea2c3956))
* **web:** start a source from the OpenProject mapping and name unmatched people in a run ([c618674](https://github.com/Heliopsy/tix/commit/c618674a4d26e70d331992798dedd45fa3cf9906))


### Bug Fixes

* bound concat's preallocation, keep redirects on site and refuse .. in mapping paths ([5ab0061](https://github.com/Heliopsy/tix/commit/5ab0061c4cd83afb0af706cd4256a3e5689349a5))
* **store:** build concat's result without a capacity summed from both runs ([63531e1](https://github.com/Heliopsy/tix/commit/63531e13943fe38af92341330afa1d643fbf4741))
* **taskio:** drop an unused reader field the linter caught ([5395748](https://github.com/Heliopsy/tix/commit/53957482d880760ba975885574077d348cca1cd5))
* **web:** close the handoff media block the rebase split ([e49e9cf](https://github.com/Heliopsy/tix/commit/e49e9cf6da038d2dd738bd744f8ba0f2efeb0c4a))
* **web:** give the import tables the standard row states ([caabeb8](https://github.com/Heliopsy/tix/commit/caabeb8794d733629f6d0b51de6ba86af73b410c))
* **web:** keep the import file field and inbox times inside their boxes ([5a5e6a6](https://github.com/Heliopsy/tix/commit/5a5e6a628bf1c1e3d217012fe40e33056a046298))
* **web:** let the channel wrap, and keep the tests on the new words ([3c9a9f2](https://github.com/Heliopsy/tix/commit/3c9a9f2c4c6baee31b4c666066fffe323802d6e5))
* **web:** let the docs redirect reach the audit log and import-export guides ([1ce2024](https://github.com/Heliopsy/tix/commit/1ce20241fbe1b1510d4f5b5e354c01335e1935a8))
* **web:** open a history row's raw entry in a wide dialog ([d4245f9](https://github.com/Heliopsy/tix/commit/d4245f98782f881c1596887a6ad5629bc599caad))
* **web:** share the sync mapping upload with import and read export dates from the account ([5ef11ee](https://github.com/Heliopsy/tix/commit/5ef11ee446ac75ec98d583f59b7e0d67f3aac596))
* **web:** wire rows a live activity refresh draws into htmx ([62f04ce](https://github.com/Heliopsy/tix/commit/62f04cebd27556152488cfc9591f4954d6b479d6))

## [0.44.0](https://github.com/Heliopsy/tix/compare/v0.43.0...v0.44.0) (2026-11-06)


### ⚠ BREAKING CHANGES

* **cmd:** on a machine with no configuration and no database at the default path, the first command asks (terminal) or exits 6 instead of creating ~/.local/share/tix/tix.db. Run `tix init` or set target: local.
* tenant admins and tokens holding * can no longer create tenants. Grant the first global admin from the server's shell before relying on tenant creation over the API.

### Features

* **cmd:** say where commands go, and send the configured token from every command ([eca2b82](https://github.com/Heliopsy/tix/commit/eca2b82a8debae61ec4fa33bceafbd4c7a4a407c))
* **config:** ssh.public_address names where people reach the SSH listener ([da14147](https://github.com/Heliopsy/tix/commit/da14147ddc6c99227e84023241b5a01c00287d78))
* global admins, and tenants created with their first admins ([7be6cf4](https://github.com/Heliopsy/tix/commit/7be6cf4a15ae0188429398fafcbc683effcb60c2))
* **web:** a Connect an agent screen with every command filled in ([83d47ba](https://github.com/Heliopsy/tix/commit/83d47ba6050073e5c65b1e16d6730f2d3bbe34b4))
* **web:** filter the list, board and lanes by project ([a4d4ab9](https://github.com/Heliopsy/tix/commit/a4d4ab994856edc636cc20fa90ae26b623082f1d))
* **web:** hand a task to a coding agent from its screen ([809beb2](https://github.com/Heliopsy/tix/commit/809beb2bee68cc00de07144c112a1eb1a15f1e15))
* **web:** put a calendar back beside the typed due date ([88590e9](https://github.com/Heliopsy/tix/commit/88590e9eaaad8158edec66af2845c9d944dcb076))
* **web:** rich text mode for the description editor ([1e31cd3](https://github.com/Heliopsy/tix/commit/1e31cd35d92af17b2b0d3e30870a8f274e5ecc9d))
* **web:** show date and repeat examples up front, add day-first date formats ([e5360f1](https://github.com/Heliopsy/tix/commit/e5360f15eb71713d23b343605256c055a918a822))


### Bug Fixes

* **tui:** read the history view newest first ([ad2282f](https://github.com/Heliopsy/tix/commit/ad2282f302689aad04107558d86949e9b0d4a9b5))
* **web:** clear the layout bugs listed in known.json ([7529707](https://github.com/Heliopsy/tix/commit/752970765fbcaaea90cb88e419f15eabb8bd62c2))
* **web:** give every sync and deletion state a way back ([9ae57f4](https://github.com/Heliopsy/tix/commit/9ae57f4e89cd71ec198d9127854ed78f70502e76))
* **web:** give every table row one set of states and stop Manage leaving a ring ([4b7a035](https://github.com/Heliopsy/tix/commit/4b7a035affcbbca2a0a88b12c156d53595f67734))
* **web:** keep task list columns lined up below 1700px ([ac6ead2](https://github.com/Heliopsy/tix/commit/ac6ead2d8a162b778733002a53be09c210938c70))
* **web:** keep the filter bar inside the window with a long project name ([5fd1170](https://github.com/Heliopsy/tix/commit/5fd117099634ea72e97e107b9b9e2ab4933f1af5))
* **web:** mark the connect screen's token placeholder and its Bulgarian text as not credentials ([767923e](https://github.com/Heliopsy/tix/commit/767923e67c2032f51a871ad4f8e8237f78f5d930))
* **web:** page a task's history instead of dropping everything past 50 ([93179f6](https://github.com/Heliopsy/tix/commit/93179f6cf95881d9455fba99fce21272bbb33cb4))
* **web:** patch live updates in place so scrolling, focus and buttons stay put ([2ef53cd](https://github.com/Heliopsy/tix/commit/2ef53cd10238bc128a1ba2c705bb7af4b9ba022f))
* **web:** put the global admin scope in the token scope picker ([36211a9](https://github.com/Heliopsy/tix/commit/36211a9a68e13e0fbe22b1dd41ac3355a59b50f8))
* **web:** run a refresh asked for mid-fetch instead of dropping it ([bcca7ea](https://github.com/Heliopsy/tix/commit/bcca7ea6e4a1901b06a79366b2b321b1a9d41c69))
* **web:** wrap the space a connect command breaks at instead of letting it hang ([c8a8630](https://github.com/Heliopsy/tix/commit/c8a86307d25917205f322f7cc2ed798e9167779b))


### Dependencies

* **web:** vendor ProseMirror and markdown-it for the description editor ([f0d4a59](https://github.com/Heliopsy/tix/commit/f0d4a59a9084a74a594f8839682517b570c5a917))

## [0.43.0](https://github.com/Heliopsy/tix/compare/v0.42.0...v0.43.0) (2026-11-05)


### Features

* **sync:** sources keep their own settings ([883f664](https://github.com/Heliopsy/tix/commit/883f664d97c48481543f9ec7f9cbcbdc678fa6fd))


### Bug Fixes

* **fields:** drop the indexed flag that nothing used ([4907ebf](https://github.com/Heliopsy/tix/commit/4907ebfb981894f84c3700a803aa4570d892ebf7))
* **web:** replace expander sections with header buttons and dialogs ([9ed293c](https://github.com/Heliopsy/tix/commit/9ed293cac9a93bb67b1194ab6d90f1a17661866d))
* **web:** show the housekeeping value field only when it is needed ([b868d98](https://github.com/Heliopsy/tix/commit/b868d98e6cc7a96e8defc9c1a3feba76059aeb6d))

## [0.42.0](https://github.com/Heliopsy/tix/compare/v0.41.0...v0.42.0) (2026-11-05)


### Features

* **api:** describe every query and path parameter ([#183](https://github.com/Heliopsy/tix/issues/183)) ([f81d3dc](https://github.com/Heliopsy/tix/commit/f81d3dc1448516643c85ca60ddb2169cf678076b))


### Bug Fixes

* **api:** clear a task's due date with null over HTTP ([f9a9c6f](https://github.com/Heliopsy/tix/commit/f9a9c6f16d28b31788ba8a38b98195fcedeecf97))
* **scripts:** keep touch emulation in phone and tablet screenshots ([e45b485](https://github.com/Heliopsy/tix/commit/e45b4857a789f1b6931a270ade6e6273c4c233d4))
* **web:** keep buttons on one line and draw arrows as icons ([9c64d74](https://github.com/Heliopsy/tix/commit/9c64d741ee1ab3d5a33cd2080e00c7955f3c8f68))
* **web:** stop offering a phone what it cannot use, and let toolbar notes flow ([cae3f1d](https://github.com/Heliopsy/tix/commit/cae3f1da6eb50ffd83ae86a16509fb6154682912))

## [0.41.0](https://github.com/Heliopsy/tix/compare/v0.40.0...v0.41.0) (2026-11-05)


### Features

* **api:** describe every operation in the OpenAPI document ([4d9cee7](https://github.com/Heliopsy/tix/commit/4d9cee7fbdc8701d7a5904f11b3edc2d184885e6))


### Bug Fixes

* **cli:** plainer help text ([9c2dfdc](https://github.com/Heliopsy/tix/commit/9c2dfdcae457d437ef65d731233fc06994f7ef20))
* **web:** plainer wording across the interface ([790f29e](https://github.com/Heliopsy/tix/commit/790f29e3c9f4cfb0746e5c495820eb8cb69c8475))

## [0.40.0](https://github.com/Heliopsy/tix/compare/v0.39.0...v0.40.0) (2026-11-05)


### Features

* **mcp:** serve the API as MCP tools generated from the OpenAPI document ([294c7e3](https://github.com/Heliopsy/tix/commit/294c7e30e62893100fca6a27b73290240f0f6d03))

## [0.39.0](https://github.com/Heliopsy/tix/compare/v0.38.1...v0.39.0) (2026-11-04)


### Features

* **api:** generate the OpenAPI document from the capability registry ([39fe07c](https://github.com/Heliopsy/tix/commit/39fe07ca14aa3625fb17cc22f47cca81ac015f1b))


### Dependencies

* **deps:** bump pgx to v5.12.0 and modernc sqlite to v1.61.1 ([1e1b9e0](https://github.com/Heliopsy/tix/commit/1e1b9e02f4eeaabbe2b10a349994b12ee305a072))
* **deps:** move markdown rendering to goldmark v2 ([d8404a8](https://github.com/Heliopsy/tix/commit/d8404a86f5cdf55df471630aeef50a1c257ef2c0))
* **deps:** move YAML to go.yaml.in/yaml/v4 ([9360424](https://github.com/Heliopsy/tix/commit/9360424ed2038757c1c80993d882b837ef0040a5))

## [0.38.1](https://github.com/Heliopsy/tix/compare/v0.38.0...v0.38.1) (2026-11-04)


### Bug Fixes

* **web:** keep heading and create-form tips on a wrapping flex line, and give segments room ([86df0d7](https://github.com/Heliopsy/tix/commit/86df0d7e99dd089ed5ec0ec0cafcf23e0802b120))
* **web:** make settings read plainly on a phone, and fix the same patterns elsewhere ([237916c](https://github.com/Heliopsy/tix/commit/237916ce0569fd21d7569c5d301acfcea4d58318))


### Dependencies

* screenshot every web page and popup with just screenshots ([3614e51](https://github.com/Heliopsy/tix/commit/3614e51c82cd94c4c21216d50cea4d31b09427e9))

## [0.38.0](https://github.com/Heliopsy/tix/compare/v0.37.0...v0.38.0) (2026-11-04)


### Features

* **cli:** set a task's lease when adding it ([b6702c7](https://github.com/Heliopsy/tix/commit/b6702c704a4d9c50fc38aab5b112acd9042c7b87))

## [0.37.0](https://github.com/Heliopsy/tix/compare/v0.36.0...v0.37.0) (2026-11-03)


### Features

* **web:** clean up one project now from its board ([adc1ac8](https://github.com/Heliopsy/tix/commit/adc1ac83f29fbc00bfa5b662c452344b4f6015a5))

## [0.36.0](https://github.com/Heliopsy/tix/compare/v0.35.0...v0.36.0) (2026-11-02)


### Features

* **web:** arrange the sidebar by use ([#161](https://github.com/Heliopsy/tix/issues/161)) ([5dee15d](https://github.com/Heliopsy/tix/commit/5dee15dc0fdd4caaa5e532666357024b46c57325))


### Bug Fixes

* **cli:** say where a claim's lease comes from and that ssh watch takes -o table ([#163](https://github.com/Heliopsy/tix/issues/163)) ([54b5ecf](https://github.com/Heliopsy/tix/commit/54b5ecfad90b7edbc6f22a9e2c5c2a575d541ebe))

## [0.35.0](https://github.com/Heliopsy/tix/compare/v0.34.0...v0.35.0) (2026-11-02)


### Features

* **auth:** log in from the CLI with an enrolled SSH key ([#157](https://github.com/Heliopsy/tix/issues/157)) ([3c4738f](https://github.com/Heliopsy/tix/commit/3c4738f3c8d2dcd9c330d0b05f6836e774dcafb8))

## [0.34.0](https://github.com/Heliopsy/tix/compare/v0.33.0...v0.34.0) (2026-11-02)


### Features

* set claim lease length per project and per task ([#159](https://github.com/Heliopsy/tix/issues/159)) ([06c20c7](https://github.com/Heliopsy/tix/commit/06c20c7bee2f48f7a6dd2e7253c449ad2a16df76))
* **ssh:** stream watch over ssh and open sessions on a start menu ([#156](https://github.com/Heliopsy/tix/issues/156)) ([83488bc](https://github.com/Heliopsy/tix/commit/83488bc33a1e4e6e3ace9582d56bb0b8e72600d8))

## [0.33.0](https://github.com/Heliopsy/tix/compare/v0.32.1...v0.33.0) (2026-11-02)


### Features

* clean up finished tasks and the trash per tenant and project ([#154](https://github.com/Heliopsy/tix/issues/154)) ([3c8bad3](https://github.com/Heliopsy/tix/commit/3c8bad3065cdd005f3ea9725dbac228d1164d2ce))

## [0.32.1](https://github.com/Heliopsy/tix/compare/v0.32.0...v0.32.1) (2026-11-02)


### Bug Fixes

* **web:** land settings redirects on their section and state the calendar feed ([#152](https://github.com/Heliopsy/tix/issues/152)) ([75d5cef](https://github.com/Heliopsy/tix/commit/75d5cefc96d9a7671faa9dca211d788829722a63))

## [0.32.0](https://github.com/Heliopsy/tix/compare/v0.31.0...v0.32.0) (2026-11-02)


### Features

* **web:** open what changed from the version in the sidebar ([#151](https://github.com/Heliopsy/tix/issues/151)) ([dc18454](https://github.com/Heliopsy/tix/commit/dc1845431f54bd8eb0516ecaaf8164f37e49614a))

## [0.31.0](https://github.com/Heliopsy/tix/compare/v0.30.0...v0.31.0) (2026-11-02)


### Features

* **web:** redesign the release screen around one status card ([#149](https://github.com/Heliopsy/tix/issues/149)) ([768a287](https://github.com/Heliopsy/tix/commit/768a287a0e79d5c61259e927c397304e745d6d8f))


### Bug Fixes

* **web:** start the Configure and Data groups folded ([#148](https://github.com/Heliopsy/tix/issues/148)) ([8bc5876](https://github.com/Heliopsy/tix/commit/8bc58764ae4fa7f841815c1932c72fc93578f376))

## [0.30.0](https://github.com/Heliopsy/tix/compare/v0.29.1...v0.30.0) (2026-11-01)


### Features

* let a tenant turn its trash off so deletes are permanent ([#142](https://github.com/Heliopsy/tix/issues/142)) ([99b9783](https://github.com/Heliopsy/tix/commit/99b97835667e0f988726feca23aa3b99f1ab4191))
* name projects your way in pickers and draw keys upper case ([#145](https://github.com/Heliopsy/tix/issues/145)) ([6463d4f](https://github.com/Heliopsy/tix/commit/6463d4f2c0b26280d575841eba4699b3e55ad940))
* **web:** redesign the task screen as a header, a main column and a properties panel ([#143](https://github.com/Heliopsy/tix/issues/143)) ([a7c562e](https://github.com/Heliopsy/tix/commit/a7c562e05f1a4b036f3b022dc889c0fc46e041fd))


### Bug Fixes

* **web:** fold sidebar groups and stop the sidebar jumping on navigation ([#144](https://github.com/Heliopsy/tix/issues/144)) ([d70b5b8](https://github.com/Heliopsy/tix/commit/d70b5b85c1634091a8ee72df722c24bc9e70bb3a))

## [0.29.1](https://github.com/Heliopsy/tix/compare/v0.29.0...v0.29.1) (2026-11-01)


### Bug Fixes

* stop tix ssh hanging on a signal right after it binds, and the SSH flakes behind [#102](https://github.com/Heliopsy/tix/issues/102) ([#140](https://github.com/Heliopsy/tix/issues/140)) ([05b44c4](https://github.com/Heliopsy/tix/commit/05b44c45a6cc02fa3e86740dadc8ac9507b2d311))

## [0.29.0](https://github.com/Heliopsy/tix/compare/v0.28.0...v0.29.0) (2026-11-01)


### Features

* an inbox of mentions, assignments, comments and status changes, with personal notification channels ([#135](https://github.com/Heliopsy/tix/issues/135)) ([1331ca9](https://github.com/Heliopsy/tix/commit/1331ca9246c956368dbc226ba9ab8b5a853e2bd4))
* bulk task actions and CSV export of task listings ([#134](https://github.com/Heliopsy/tix/issues/134)) ([57175b2](https://github.com/Heliopsy/tix/commit/57175b2bed96bdc442810ec2c6bb23ef91e88b68))
* is:trashed lists the trash, and the browser has a Trash screen ([#128](https://github.com/Heliopsy/tix/issues/128)) ([57d349b](https://github.com/Heliopsy/tix/commit/57d349b28686e98a4679b55ff2c407defdd06e94))
* quick-add syntax for creating a task from one line ([#127](https://github.com/Heliopsy/tix/issues/127)) ([3ce3dc7](https://github.com/Heliopsy/tix/commit/3ce3dc7d4febb08bb8a02efdfb39ec4225ad566e))
* render task text as Markdown and tick checklists in place ([#129](https://github.com/Heliopsy/tix/issues/129)) ([b99be14](https://github.com/Heliopsy/tix/commit/b99be1455b7800f54efac1782efd1bde0109872b))
* saved filters, My work and recently viewed in the sidebar ([#136](https://github.com/Heliopsy/tix/issues/136)) ([739e95f](https://github.com/Heliopsy/tix/commit/739e95f088dea63a82d69fe7c5f119d6538fa3af))
* snooze a task until later, hidden from listings and claim queues until it wakes ([#130](https://github.com/Heliopsy/tix/issues/130)) ([1331ca9](https://github.com/Heliopsy/tix/commit/1331ca9246c956368dbc226ba9ab8b5a853e2bd4))
* subscribe to your due dates from a calendar app ([#131](https://github.com/Heliopsy/tix/issues/131)) ([b0426be](https://github.com/Heliopsy/tix/commit/b0426be66f65cbe8ced1075d2cea5f18eff826ed))
* task templates, saved from a task and used to create tasks on every surface ([#132](https://github.com/Heliopsy/tix/issues/132)) ([1331ca9](https://github.com/Heliopsy/tix/commit/1331ca9246c956368dbc226ba9ab8b5a853e2bd4))
* **web:** a ctrl+k command palette for tasks, projects, screens and actions ([#133](https://github.com/Heliopsy/tix/issues/133)) ([d59e0fa](https://github.com/Heliopsy/tix/commit/d59e0fad8e47c49d49e1a0d7cdb644c7dda456c1))


### Bug Fixes

* **cli:** register task copy, star and unstar once ([1331ca9](https://github.com/Heliopsy/tix/commit/1331ca9246c956368dbc226ba9ab8b5a853e2bd4))


### Performance

* **web:** parse the templates once per style, not once per handler ([1331ca9](https://github.com/Heliopsy/tix/commit/1331ca9246c956368dbc226ba9ab8b5a853e2bd4))

## [0.28.0](https://github.com/Heliopsy/tix/compare/v0.27.0...v0.28.0) (2026-11-01)


### Features

* a project icon can be a built-in symbol or an uploaded image ([#113](https://github.com/Heliopsy/tix/issues/113)) ([a1c1b11](https://github.com/Heliopsy/tix/commit/a1c1b1118e560a1586940b44422575a3ca3c9132))
* arrange board columns and lanes from three dots, kept per user ([#121](https://github.com/Heliopsy/tix/issues/121)) ([c56d8d0](https://github.com/Heliopsy/tix/commit/c56d8d02f1fe50335e13b71135c555a6be777984))
* change a project's key, with old keys kept as redirecting aliases ([#116](https://github.com/Heliopsy/tix/issues/116)) ([3bc6fd2](https://github.com/Heliopsy/tix/commit/3bc6fd29ac0efd80949fb52f9b8cdfbe411c196f))
* **cli:** reach every API input field from the command line ([#115](https://github.com/Heliopsy/tix/issues/115)) ([9b8c705](https://github.com/Heliopsy/tix/commit/9b8c70595cdd7dbd4503801a45f73a03fce9b7fa))
* colour fields take a custom colour beside the palette ([#119](https://github.com/Heliopsy/tix/issues/119)) ([80244eb](https://github.com/Heliopsy/tix/commit/80244eb9dc527f2d01006bbf4d2bbb6386524cae))
* copy a task to any project, with its subtasks, comments and dependencies ([#122](https://github.com/Heliopsy/tix/issues/122)) ([5f57271](https://github.com/Heliopsy/tix/commit/5f57271dc0eef6f20cb7a3bfa4604d2a3795d23a))
* deleting a project asks what happens to its tasks ([#120](https://github.com/Heliopsy/tix/issues/120)) ([c402d3b](https://github.com/Heliopsy/tix/commit/c402d3b56c77c3a37506e7d030ef934819e4c7b3))
* **web:** new task and new project forms with a real layout, kept input on refusal ([#118](https://github.com/Heliopsy/tix/issues/118)) ([f7340fd](https://github.com/Heliopsy/tix/commit/f7340fde2c58cf3462644bb52dcecf1c011b3c75))
* **web:** three dots on every lane card with the whole task behind them ([#111](https://github.com/Heliopsy/tix/issues/111)) ([17d1152](https://github.com/Heliopsy/tix/commit/17d1152ea0d59200c1099ccdfe6036e730130b45))


### Bug Fixes

* **web:** board cards drag between columns again ([#108](https://github.com/Heliopsy/tix/issues/108)) ([2f6559b](https://github.com/Heliopsy/tix/commit/2f6559b8039925b28a87da3ff8576b36908ed254))
* **web:** let the page scroll with the pointer over a board, lanes or the list ([#112](https://github.com/Heliopsy/tix/issues/112)) ([5a2496d](https://github.com/Heliopsy/tix/commit/5a2496d8281dc31cf534fc0f2d046ba7f2675bdf))

## [0.27.0](https://github.com/Heliopsy/tix/compare/v0.26.0...v0.27.0) (2026-10-31)


### Features

* **web:** answer row and task screen actions in place, with undo ([#107](https://github.com/Heliopsy/tix/issues/107)) ([9826153](https://github.com/Heliopsy/tix/commit/9826153b1207ad0a55c31affc5b19e269121ea92))
* **web:** open a task in a dialog over the list, and rename titles where they are listed ([#103](https://github.com/Heliopsy/tix/issues/103)) ([42eae04](https://github.com/Heliopsy/tix/commit/42eae04680580d63b8193bc5a830d0da40c7d035))


### Bug Fixes

* **web:** lane cards untick, change status and priority in place ([#104](https://github.com/Heliopsy/tix/issues/104)) ([ff66d55](https://github.com/Heliopsy/tix/commit/ff66d55f6bcf32752b1615bac20415e6be28c211))


### Performance

* index task relations by task, gzip screens and assets ([#106](https://github.com/Heliopsy/tix/issues/106)) ([5cab26c](https://github.com/Heliopsy/tix/commit/5cab26c1a2dd7fd6b5ceec398db548c40506da1d))

## [0.26.0](https://github.com/Heliopsy/tix/compare/v0.25.0...v0.26.0) (2026-10-31)


### Features

* **web:** settings in sections with switches, and hover effects you can turn off ([#97](https://github.com/Heliopsy/tix/issues/97)) ([a59dc89](https://github.com/Heliopsy/tix/commit/a59dc89eeb291684e8360ca8d515a5aabd153224))
* **web:** speak the browser's language and explain the platform's terms ([#100](https://github.com/Heliopsy/tix/issues/100)) ([84e79da](https://github.com/Heliopsy/tix/commit/84e79dad6281cc67aae04657548e6258d52a71aa))


### Bug Fixes

* **web:** adding a task stays on the list, back links go back, View shows stars and repeats ([#99](https://github.com/Heliopsy/tix/issues/99)) ([98d763c](https://github.com/Heliopsy/tix/commit/98d763ce90c58b8db08026e48d6f7ea5bfb86d11))
* **web:** one heading rhythm, one page width and one control height ([#98](https://github.com/Heliopsy/tix/issues/98)) ([0294075](https://github.com/Heliopsy/tix/commit/0294075d9d4653150b1e84dd1879372c33a3457e))

## [0.25.0](https://github.com/Heliopsy/tix/compare/v0.24.0...v0.25.0) (2026-10-30)


### Features

* **web:** resizable, collapsible sidebar with one content inset ([#96](https://github.com/Heliopsy/tix/issues/96)) ([31c207b](https://github.com/Heliopsy/tix/commit/31c207b3ff7a1141f07ca33ecdd9db084dd3a49c))


### Bug Fixes

* **web:** readable placeholders and native controls in dark themes ([#95](https://github.com/Heliopsy/tix/issues/95)) ([0e4b87a](https://github.com/Heliopsy/tix/commit/0e4b87af4b9772a20b032ece37f47a2e3093c40d))


### Dependencies

* **deps:** bump bubbletea, two indirect modules and codeql-action ([#93](https://github.com/Heliopsy/tix/issues/93)) ([5c0662b](https://github.com/Heliopsy/tix/commit/5c0662b8862d0355d32e9b5b3e1376e985fba19e))

## [0.24.0](https://github.com/Heliopsy/tix/compare/v0.23.0...v0.24.0) (2026-10-30)


### Features

* star a task so it lists first for you ([#91](https://github.com/Heliopsy/tix/issues/91)) ([88bb88c](https://github.com/Heliopsy/tix/commit/88bb88ccc016d9910634d225ac9b272716395186))
* tasks that repeat when they are done ([#90](https://github.com/Heliopsy/tix/issues/90)) ([0d85c67](https://github.com/Heliopsy/tix/commit/0d85c67a548046d19b74cc210c2bd0e14b3886aa))
* **web:** draw the task screen as one lane per project ([#89](https://github.com/Heliopsy/tix/issues/89)) ([2f7a6e6](https://github.com/Heliopsy/tix/commit/2f7a6e673680422e1fa27d9b65dd28f7ff119c7a))


### Bug Fixes

* **sshd:** wait for header parses before Serve returns ([#85](https://github.com/Heliopsy/tix/issues/85)) ([3833fd3](https://github.com/Heliopsy/tix/commit/3833fd3dff03009cc2f3c65d13bdc4167f491983))


### Dependencies

* **deps:** bump modules, pinned actions and the ci toolbox ([#87](https://github.com/Heliopsy/tix/issues/87)) ([3586da9](https://github.com/Heliopsy/tix/commit/3586da9a4b63d5a10c61e5616d1d41c6eaf5a377))

## [0.23.0](https://github.com/Heliopsy/tix/compare/v0.22.0...v0.23.0) (2026-10-28)


### Features

* **web:** a design pass over every browser screen ([#83](https://github.com/Heliopsy/tix/issues/83)) ([239255e](https://github.com/Heliopsy/tix/commit/239255e2e1a824579efbdad559dcd09d9b6a2259))

## [0.22.0](https://github.com/Heliopsy/tix/compare/v0.21.2...v0.22.0) (2026-10-27)


### Features

* **web:** let adding a task leave you on the list ([5ad8ece](https://github.com/Heliopsy/tix/commit/5ad8ece7ddbff97bc3892d86f3d1cdfd4334cac4))


### Bug Fixes

* **web:** give the tasks screen back its fold on a phone ([c8f8291](https://github.com/Heliopsy/tix/commit/c8f82914f7e205cb8e7829849cb41c3ccd410006))
* **web:** make the task screen's two menus look like menus, and thin its history ([59b036a](https://github.com/Heliopsy/tix/commit/59b036a62bc1515e608383509d500676b82c6d32))

## [0.21.2](https://github.com/Heliopsy/tix/compare/v0.21.1...v0.21.2) (2026-10-27)


### Bug Fixes

* **web:** give a phone a menu button, and make Back to the list a control ([05a75ba](https://github.com/Heliopsy/tix/commit/05a75bafa8b1470d4a6b84015f193f9a15296970))

## [0.21.1](https://github.com/Heliopsy/tix/compare/v0.21.0...v0.21.1) (2026-10-27)


### Bug Fixes

* **web:** make the navigation usable on a phone ([24a6b32](https://github.com/Heliopsy/tix/commit/24a6b32588a1119d5e1362be6d8227b5da28a629))
* **web:** stop the comment editor destroying multi-line comments ([fca54cc](https://github.com/Heliopsy/tix/commit/fca54ccc35aa6940694fe95aa027f52bfc7e3283))

## [0.21.0](https://github.com/Heliopsy/tix/compare/v0.20.0...v0.21.0) (2026-10-27)


### Features

* **web:** say what changed, not just that something did ([6e19d33](https://github.com/Heliopsy/tix/commit/6e19d33a8dae405da07db59d1d0317ea47423004))

## [0.20.0](https://github.com/Heliopsy/tix/compare/v0.19.0...v0.20.0) (2026-10-26)


### Features

* **lease:** bound claim leases per tenant and per deployment ([425cd60](https://github.com/Heliopsy/tix/commit/425cd605033cf4382e8a4565a57192623420edf5))


### Bug Fixes

* **store:** stop the sqlite planner scanning every task per claim ([8ce300e](https://github.com/Heliopsy/tix/commit/8ce300e5dc2c59dd03078786dc25ca7fa0c28636))

## [0.19.0](https://github.com/Heliopsy/tix/compare/v0.18.0...v0.19.0) (2026-10-25)


### Features

* **web:** make the columns control a menu and rebuild the settings screen ([#71](https://github.com/Heliopsy/tix/issues/71)) ([8fb4267](https://github.com/Heliopsy/tix/commit/8fb4267aaa4b0fd3b41f38ea5749fe91bdbe9037))


### Bug Fixes

* **demo:** open the folded new-project form before submitting ([#69](https://github.com/Heliopsy/tix/issues/69)) ([58e4fa3](https://github.com/Heliopsy/tix/commit/58e4fa3f38311a21c98f4deddcfcab5bd0e93ac9))
* **status:** name the server answering, and stop claiming nothing serves the store ([#72](https://github.com/Heliopsy/tix/issues/72)) ([d3bb6e2](https://github.com/Heliopsy/tix/commit/d3bb6e2b701b2c15afe24ffc59d5f74199189f73))

## [0.18.0](https://github.com/Heliopsy/tix/compare/v0.17.0...v0.18.0) (2026-10-25)


### Features

* **demo:** drop the pointer, wrap at words, and name the windows ([#59](https://github.com/Heliopsy/tix/issues/59)) ([ba01b28](https://github.com/Heliopsy/tix/commit/ba01b28e0ea87d81089572a81b63ecf80eb9d58f))
* **demo:** record two agents sharing one backlog ([#56](https://github.com/Heliopsy/tix/issues/56)) ([ac2a0cf](https://github.com/Heliopsy/tix/commit/ac2a0cfa37772f7feb2c523da2d892b8cf736693))
* **ssh:** let a session name the board it opens ([#58](https://github.com/Heliopsy/tix/issues/58)) ([ee7ab0d](https://github.com/Heliopsy/tix/commit/ee7ab0dd3163e1eb2439734c538d8b975feb2133))
* **web:** rebuild the browser interface ([#68](https://github.com/Heliopsy/tix/issues/68)) ([f58d8b0](https://github.com/Heliopsy/tix/commit/f58d8b03da6a4713b6d532292e349b6a13a9ba53))


### Bug Fixes

* **demo:** end the scene when the backlog drains, not after four releases ([#67](https://github.com/Heliopsy/tix/issues/67)) ([4d137f6](https://github.com/Heliopsy/tix/commit/4d137f6a65b0198020f341679a88425638e390b9))
* **demo:** redact lease tokens in the narration, not only in tool calls ([#62](https://github.com/Heliopsy/tix/issues/62)) ([17dddf9](https://github.com/Heliopsy/tix/commit/17dddf9126e3eb77b3f0eda5309291556eaf2b33))
* **demo:** redact the event pane too, and gate the scene's JS ([#65](https://github.com/Heliopsy/tix/issues/65)) ([e9efe39](https://github.com/Heliopsy/tix/commit/e9efe396a1569184c2245581c296300f9b5850eb))
* **demo:** restore the severed stream pipe and gate the scripts with shellcheck ([#60](https://github.com/Heliopsy/tix/issues/60)) ([e653602](https://github.com/Heliopsy/tix/commit/e6536028086289a65ec22559474034ebf0137d4a))
* **demo:** share one checkout, pin the fold width, and rebuild before filming ([#61](https://github.com/Heliopsy/tix/issues/61)) ([be9832a](https://github.com/Heliopsy/tix/commit/be9832a4ace52e84e68a514bb91ac3ecb6871934))
* **demo:** strip the flash query from the epic ref and stop the silent misses around it ([#63](https://github.com/Heliopsy/tix/issues/63)) ([22d64e2](https://github.com/Heliopsy/tix/commit/22d64e25b3655a1d9b16608637adb531b039b37c))
* **web:** keep the open-work default across the task screen's own links ([#64](https://github.com/Heliopsy/tix/issues/64)) ([0782e2d](https://github.com/Heliopsy/tix/commit/0782e2d1b6409e69ee63354a3c69eed811e793ee))
* **web:** open the task list on the work, not on what is finished ([#57](https://github.com/Heliopsy/tix/issues/57)) ([860708c](https://github.com/Heliopsy/tix/commit/860708cd63239746fb7b2a1a7d63b45a1be41ad1))
* **web:** refresh the project board instead of deferring forever ([#54](https://github.com/Heliopsy/tix/issues/54)) ([60d9a44](https://github.com/Heliopsy/tix/commit/60d9a44f342c9b13b7d573d92fd3627ca6c75389))

## [0.17.0](https://github.com/Heliopsy/tix/compare/v0.16.0...v0.17.0) (2026-10-23)


### Features

* second factor (TOTP) across the browser, tix login and ssh ([#51](https://github.com/Heliopsy/tix/issues/51)) ([ec209d1](https://github.com/Heliopsy/tix/commit/ec209d19819ddd8522d59afda95616ab58a2de7e))
* **web:** move the colour scheme onto a switch in the sidebar ([#48](https://github.com/Heliopsy/tix/issues/48)) ([51d91f4](https://github.com/Heliopsy/tix/commit/51d91f46a83a0ab0106127c47aec37f56a163304))


### Bug Fixes

* **sshd:** narrow a wide host key instead of refusing to start ([#50](https://github.com/Heliopsy/tix/issues/50)) ([6c31003](https://github.com/Heliopsy/tix/commit/6c31003bc19175611bb7d76a1dabe5fdadcf8b3f))

## [0.16.0](https://github.com/Heliopsy/tix/compare/v0.15.1...v0.16.0) (2026-10-23)


### Features

* **web:** the sign-in screen looks finished ([61da56f](https://github.com/Heliopsy/tix/commit/61da56fc1a298a705401441817cea8382260819f))
* **web:** the task screens update themselves ([2c1485b](https://github.com/Heliopsy/tix/commit/2c1485bb9b43d5b2e051a2a95388d0cf5798bdd3))


### Bug Fixes

* **postgres:** listen before the subscription is handed back ([74d245a](https://github.com/Heliopsy/tix/commit/74d245ac0787bebaac5ebc13cf3b4b9647b6c234))
* **service,cmd:** the lease guards the work product ([8cea5c0](https://github.com/Heliopsy/tix/commit/8cea5c055db9c708f3133decdbabf149edb1d406))
* **service,cmd:** the lease guards the work product ([4665330](https://github.com/Heliopsy/tix/commit/466533015ccb0b27c91a5c64d216b4953d32345e))
* **service,cmd:** the lease guards the work product ([71570f1](https://github.com/Heliopsy/tix/commit/71570f14ee2e6f413912b2944f35ac5ff5d49deb))
* **web:** a rendered screen forbids storage ([8df5381](https://github.com/Heliopsy/tix/commit/8df5381965bc3258f5e49e899101e7a8dcbea50f))
* **web:** centre the sign-in group, and soften the glow per scheme ([8d168b9](https://github.com/Heliopsy/tix/commit/8d168b9dbe3e605bc003f255475944ae5641f7bf))


### Performance

* **outbox,store:** wake the event tailer on a commit instead of a ticker ([f501c0f](https://github.com/Heliopsy/tix/commit/f501c0f640449a21d8e041400944859e3f0808be))


### Dependencies

* move to go 1.27.3 for GO-2026-6809 ([31967ae](https://github.com/Heliopsy/tix/commit/31967ae609b9cb640c1feb248e79eff1e483f8dd))

## [0.15.1](https://github.com/Heliopsy/tix/compare/v0.15.0...v0.15.1) (2026-10-10)


### Bug Fixes

* clear six defects a review parked as low severity ([8327a87](https://github.com/Heliopsy/tix/commit/8327a87d1923e906267f4f71e240e318bb0064d5))
* **tui,web,service,store:** clear six parked defects ([3f1f719](https://github.com/Heliopsy/tix/commit/3f1f719fea63351f50dfc5065fdb00148e9d21fa))
* **web:** a listing that read part of itself says so ([bd06fbe](https://github.com/Heliopsy/tix/commit/bd06fbeec6587a7227f7efb038cc00a53cb53eb8))
* **web:** a listing that read part of itself says so ([cd7c576](https://github.com/Heliopsy/tix/commit/cd7c57642f4b37c5d7844400061f4b538647f437))


### Dependencies

* give cover the timeout the other full-suite runs have ([755ee57](https://github.com/Heliopsy/tix/commit/755ee57c227062be11f44d8f15e2b2be855d219f))
* make just spec check the baseline, not only the pending changes ([c8c4385](https://github.com/Heliopsy/tix/commit/c8c4385aead29bafd4c26a3d9d77ca6b99e58741))

## [0.15.0](https://github.com/Heliopsy/tix/compare/v0.14.0...v0.15.0) (2026-10-10)


### ⚠ BREAKING CHANGES

* **cmd:** `tix token create` now mints a token that stops working after ninety days. A script that relied on an omitted --expires meaning "never" will keep working for ninety days and then fail with invalid_credentials, exit 5. `--expires never` is the only way to mint a token that does not expire; an empty --expires takes the default. The HTTP API keeps no default and is unchanged.

### Features

* **cmd:** tix token create defaults to a 90-day expiry ([af561da](https://github.com/Heliopsy/tix/commit/af561da52d94767102eafd72ae2d4ac6fd82d94b))
* **web,service,cmd:** admin token revocation, a 90-day cli expiry default, and the webhook secret ([365811e](https://github.com/Heliopsy/tix/commit/365811eb463b7ea8cb1c397336ac1c2c3b90b53f))
* **web:** settings owns every session preference ([780cb9b](https://github.com/Heliopsy/tix/commit/780cb9bccb863d2d13d6d383c786658860c558cd))


### Bug Fixes

* **web,service:** annotate three gosec findings that are names, not secrets ([3ea637e](https://github.com/Heliopsy/tix/commit/3ea637e52df191b3bafb1b051cad855537866e9c))

## [0.14.0](https://github.com/Heliopsy/tix/compare/v0.13.1...v0.14.0) (2026-10-09)


### Features

* **web:** switch the task screen between a list and a merged board ([e6b902c](https://github.com/Heliopsy/tix/commit/e6b902c78cdbb65fba0c45b3eb121929a1db667e))
* **web:** switch the task screen between a list and a merged board ([3224869](https://github.com/Heliopsy/tix/commit/3224869eebb409eae755d6f98d4a34ed8d57cc01))


### Bug Fixes

* **ci:** give the CLA action a signature branch, and exclude bots ([533e069](https://github.com/Heliopsy/tix/commit/533e0694b43e16dbc72848a874a83688574348f1))
* **ci:** stop release-please proposing a version behind the manifest ([8c8b378](https://github.com/Heliopsy/tix/commit/8c8b378349591a55c4781126004079e791b7e11f))
* **demo:** re-seeding replaces the agent token it left behind ([409e6c0](https://github.com/Heliopsy/tix/commit/409e6c07f3b800d3bc5c105d82f722caa7b5d773))
* **web,service:** present an issued token as a secret, redraw refused forms, and hold token names unique ([2777433](https://github.com/Heliopsy/tix/commit/277743356155a62635e030f0844c4353c4932ecd))
* **web:** a refused token form comes back with its expiry choice selected ([58466fa](https://github.com/Heliopsy/tix/commit/58466faab55a90b68d494bb86a5e1ad5086cb6ba))
* **web:** make the API token screen usable and its names unambiguous ([281dcb2](https://github.com/Heliopsy/tix/commit/281dcb2df54e2ee834a343bbe52d0f52f93593de))
* **web:** name two same-named workflows apart when a board is refused ([df076a8](https://github.com/Heliopsy/tix/commit/df076a802686a3828d61ea1d19c7d8c1cac89c39))
* **web:** return a board move to the card it was made on ([ba79f8d](https://github.com/Heliopsy/tix/commit/ba79f8daff21c10a255849d856c80767cfb4b87c))
* **web:** say which refusal it is when only one workflow group is listed ([fda1dc7](https://github.com/Heliopsy/tix/commit/fda1dc7dd48754a87d1093d98bc3657c8c7bdd1f))


### Performance

* **web:** build the board only for the reader looking at one ([3bca85e](https://github.com/Heliopsy/tix/commit/3bca85ea1cca8af23dac5172b6bc8c8b2597449f))

## [0.13.1](https://github.com/Heliopsy/tix/compare/v0.13.0...v0.13.1) (2026-10-09)


### Dependencies

* **deps:** bump modernc.org/sqlite from 1.59.0 to 1.60.1 ([#30](https://github.com/Heliopsy/tix/issues/30)) ([6eede8f](https://github.com/Heliopsy/tix/commit/6eede8faee133ce64c6ecb96288fc3e8ae72876f))
* golangci-lint 2.14.0, which can read go 1.27.2 export data ([64876c4](https://github.com/Heliopsy/tix/commit/64876c45bc0e6c5873ecacda99721f3ab53efa81))
* move to go 1.27.2 for the standard library security fixes ([aa098a6](https://github.com/Heliopsy/tix/commit/aa098a6751356355992dff862f94ea5e4bad5213))
* pin gosec to the commit that can read go 1.27.2 export data ([e5d0855](https://github.com/Heliopsy/tix/commit/e5d0855d1edb6db8da41e5bfecb1dc62e60e7149))

## [0.13.0](https://github.com/Heliopsy/tix/compare/v0.12.0...v0.13.0) (2026-09-30)


### Features

* **core,service,tui,web:** give blocked, waiting and cancelled work their own category ([114f3d3](https://github.com/Heliopsy/tix/commit/114f3d36459ccd7fe393e4a27fedddeb9bf21664))
* **core,tui,web:** widen the state category vocabulary so colour follows meaning ([95bbb17](https://github.com/Heliopsy/tix/commit/95bbb17c35d378bc7e1ad8d4224f7f215cdbc360))
* **service,cli,web,tui:** let an administrator take a held lease ([253536b](https://github.com/Heliopsy/tix/commit/253536b49084c8d909c6e469838b03c12634504a))
* **service,cli,web,tui:** let an administrator take a held lease ([6e92373](https://github.com/Heliopsy/tix/commit/6e92373c2713151d3260a6a966c38b97294c3588))
* **sshd:** learn the real client address behind an L4 proxy ([2e57244](https://github.com/Heliopsy/tix/commit/2e572444f83e9cb712f6153443dd441b5edc4854))
* **sshd:** read the client address from a trusted proxy's PROXY header ([7b53546](https://github.com/Heliopsy/tix/commit/7b5354692a89a53d05fb43261353a2edfc3fad18))


### Bug Fixes

* **core,web:** hold a workflow key to a shape a URL can carry ([9c8ad91](https://github.com/Heliopsy/tix/commit/9c8ad91a5d802da2df20b1e18eef3a86ab4ecd83))
* **service:** announce the transition a lease expiry reverts ([0aa02a8](https://github.com/Heliopsy/tix/commit/0aa02a81c00f23a49c1ca64ae1d35d0545320add))
* **store,presence,service:** escape query wildcards, honour the heartbeat cadence, and keep one lease guard ([ddcfaa9](https://github.com/Heliopsy/tix/commit/ddcfaa950cf35ff39d7a38cc990c0d0ccd240ac1))
* **store,presence,service:** escape query wildcards, judge staleness per server, and keep one lease guard ([8b9b1d5](https://github.com/Heliopsy/tix/commit/8b9b1d5d2eb668e110c84164a3eac95d7d139d10))
* **store,service,core:** read hosts from the reader pool, announce reverted transitions, and hold workflow keys to a url-safe shape ([29807db](https://github.com/Heliopsy/tix/commit/29807dbfb61db089b09df38475b31936dd5e3e0e))
* **web,service:** clear blanked fields, stop hidden projects hiding tasks, page the feed and the delivery log ([b6c444e](https://github.com/Heliopsy/tix/commit/b6c444e166e88e7cc9f4c1a095bfa83e5de3a9bf))
* **web:** clear a blanked field, keep hidden projects from hiding tasks, page the feed and the delivery log ([b131058](https://github.com/Heliopsy/tix/commit/b13105853fd005051b6703060701178269336821))


### Performance

* **store,service:** resolve a host through the reader pool ([51b161f](https://github.com/Heliopsy/tix/commit/51b161fb3a4e8682396bc750234f6583d2923024))

## [0.12.0](https://github.com/Heliopsy/tix/compare/v0.11.0...v0.12.0) (2026-09-30)


### Features

* **cli,tui,web:** make due dates reachable and legible on every surface ([1283e9a](https://github.com/Heliopsy/tix/commit/1283e9afcc724921cd16744479ee21d0f46fd969))
* **cli,tui,web:** make due dates reachable and legible on every surface ([96e451f](https://github.com/Heliopsy/tix/commit/96e451fdb8a364d03277ebbbfade634664661fe1))


### Bug Fixes

* **claim:** judge terminal per workflow and guard the sweeper's clear ([af52a5f](https://github.com/Heliopsy/tix/commit/af52a5fb01886d00fc0c82c655913da53652ff3a))
* **service,store:** judge terminal states per workflow and stop the sweeper clearing a live lease ([fd55c35](https://github.com/Heliopsy/tix/commit/fd55c35e4057790703467f1e78b36c006439fa6f))
* **store:** scope tenant_domains and derive the isolation guards from the schema ([d68688b](https://github.com/Heliopsy/tix/commit/d68688b977b048eed53439c3c9d74828a92a9d10))
* **store:** scope tenant_domains and derive the isolation guards from the schema ([1b10318](https://github.com/Heliopsy/tix/commit/1b10318c9c98a67b9b0547e6b50d76da5d018091))
* **tui,output:** measure text in terminal cells, not runes ([c4b28f2](https://github.com/Heliopsy/tix/commit/c4b28f282e45716d27f91407b17f93abc1e5f62d))
* **tui,output:** measure text in terminal cells, not runes ([7422a84](https://github.com/Heliopsy/tix/commit/7422a84d4339e7f42eaabcbd3f7ad2a642fc984b))
* **tui:** the due legend entry read "due due within a week" ([e0449f5](https://github.com/Heliopsy/tix/commit/e0449f52055685484f9b1b9b1d720287477a56a8))
* **web:** keep the workflow fields the editor does not render ([e1acbff](https://github.com/Heliopsy/tix/commit/e1acbfffa3e66e2a3ef9dab2bbe3f47277284f2e))
* **web:** refuse an unreadable terminal field, and spec the merge ([c15a5c2](https://github.com/Heliopsy/tix/commit/c15a5c2b5de553257467480eef1da320709f22ff))
* **web:** the workflow editor keeps the fields it does not show ([5880bfd](https://github.com/Heliopsy/tix/commit/5880bfd212fd501d0d1d85133426e31a1741f71e))


### Dependencies

* give test-postgres the timeout test already has ([4bef3a6](https://github.com/Heliopsy/tix/commit/4bef3a66130ff96b03785720f68b518a22a50b52))
* give test-postgres the timeout test already has ([54b333a](https://github.com/Heliopsy/tix/commit/54b333a87cdce5acaea5c45422bfda90bce70877))
* give test-postgres the timeout test already has ([9f0118a](https://github.com/Heliopsy/tix/commit/9f0118ad4056f6dee854d3e581cb6f90aa741922))

## [0.11.0](https://github.com/Heliopsy/tix/compare/v0.10.0...v0.11.0) (2026-09-30)


### Features

* **api:** accept a route on a task ([ea4b3d4](https://github.com/Heliopsy/tix/commit/ea4b3d43be530c7118ee3d801d3d0abfe8923413))
* **capability:** register applying a route as its own operation ([1372588](https://github.com/Heliopsy/tix/commit/137258837c1c9c69731602e4ea9201fedc99c640))
* **cli:** tix task mv --hops finds the route and prints it first ([10313d9](https://github.com/Heliopsy/tix/commit/10313d902cae0c596147f546a6885e51bea7881f))
* **core:** reachability over a workflow, shared by every surface ([6f6dd9b](https://github.com/Heliopsy/tix/commit/6f6dd9b357037b4e8479d382eb281c86820629ba))
* **service:** apply a route one ordinary transition per hop ([3d96c59](https://github.com/Heliopsy/tix/commit/3d96c59f36e35667ed423e7c6739bec77d347800))
* **tui:** a command palette, from the one list the help overlay already read ([5cbf7b1](https://github.com/Heliopsy/tix/commit/5cbf7b1cfa9e075503ee7628d26e452e411102b9))
* **tui:** edit a task body as prose, and the whole task on one form ([25f8806](https://github.com/Heliopsy/tix/commit/25f88068902d6477ede49a7e4f6621939094e15a))
* **tui:** give every input mode one panel ([b5d57fb](https://github.com/Heliopsy/tix/commit/b5d57fb7789095e66b2bd10b60b212853ffe4666))
* **tui:** one edit key, and p cycles a task's priority ([12f95d1](https://github.com/Heliopsy/tix/commit/12f95d110426c64e1ccc02340477e005ac6ecfcd))
* **tui:** redraw the board around title-led cards ([2a86fec](https://github.com/Heliopsy/tix/commit/2a86fec5428b17cc62dd3d0cc41a68f3ca4313d0))
* **tui:** the transition picker offers routes ([e388057](https://github.com/Heliopsy/tix/commit/e388057bb4268b343cad7150da1bc02f608cc4a5))
* **web:** routes on the task screen and the board ([c722b39](https://github.com/Heliopsy/tix/commit/c722b3950c683c9856ae2beb0aa009e0690c6542))


### Bug Fixes

* **tui:** answer the palette key on the settings and help screens too ([3191b3e](https://github.com/Heliopsy/tix/commit/3191b3e721824f16291927d72bec6e1ad695f8ba))
* **tui:** line the project list up whatever icon a project carries ([7a724bd](https://github.com/Heliopsy/tix/commit/7a724bd5170d70c5ab298f82914c94cc99da956e))
* **tui:** stop guessing why a conflict happened, and clear it on the way out ([7c05ed4](https://github.com/Heliopsy/tix/commit/7c05ed47b33778320ad1934202c63ca0ba4ecb7f))
* **tui:** stop marking a due date on every card ([6fccee5](https://github.com/Heliopsy/tix/commit/6fccee5bf49fe031c77749d82d76c3d498d2242e))
* **tui:** wrap the task body instead of clipping it ([2a186d8](https://github.com/Heliopsy/tix/commit/2a186d8a0ac205d89288c834c2abf488a7e2174b))

## [0.10.0](https://github.com/Heliopsy/tix/compare/v0.9.0...v0.10.0) (2026-09-28)


### Features

* **cli:** add tix status across the command line, the api and the browser ([d1a9136](https://github.com/Heliopsy/tix/commit/d1a913619d02cf0953edb6686c1aef828f725edf))
* **service:** report the installation, its servers and its work ([c1ca1ff](https://github.com/Heliopsy/tix/commit/c1ca1ff9ff9547dc093033ab4ec4e8ef1dad9b48))
* **store:** register server processes in an installation-scoped table ([fb12f2b](https://github.com/Heliopsy/tix/commit/fb12f2b8d6ba7229c1b93a80a3ca3498cc05e410))


### Bug Fixes

* **ci:** stop release-please re-proposing a version already shipped ([184c113](https://github.com/Heliopsy/tix/commit/184c113b3d81e6e6b16e058bd40267951f8393d5))
* **status:** keep trying to register a server the database was too busy for ([6821562](https://github.com/Heliopsy/tix/commit/68215622f9b71a21f1fdebf4ed59d6d7dbc883b0))
* **status:** stop a dead server's uptime climbing, and count in words ([c641d72](https://github.com/Heliopsy/tix/commit/c641d720cca87662b56ecc3277a48a07e54a3807))

## [0.9.0](https://github.com/Heliopsy/tix/compare/v0.8.0...v0.9.0) (2026-09-27)


### Features

* **tui:** administer the tenant from the terminal ([d0d6dc7](https://github.com/Heliopsy/tix/commit/d0d6dc74b91165de5d53584b8cc058bc226b7c42))


### Bug Fixes

* **test:** stop the build cache sizing the mutation timeout ([74072ee](https://github.com/Heliopsy/tix/commit/74072ee11289bd05da7caa6d141db3994b9d73ce))


### Dependencies

* **deps:** bump codeql-action to v4.38.2 and pflag to v1.0.10 ([2870ee5](https://github.com/Heliopsy/tix/commit/2870ee574fc1943fc15a6948eab235edff4ccf9e))

## [0.8.0](https://github.com/Heliopsy/tix/compare/v0.7.0...v0.8.0) (2026-09-27)


### Bug Fixes

* **ci:** attest the image tag that was actually pushed ([8295907](https://github.com/Heliopsy/tix/commit/8295907fc2077221ee42d344a392faa87f16353c))
* **ci:** drop the child-digest check that refused every correct digest ([295494c](https://github.com/Heliopsy/tix/commit/295494cb09c7ee9ee05f79485942639d8792ca21))
* **ci:** stop the CLA bot locking the release pull request ([06de58a](https://github.com/Heliopsy/tix/commit/06de58ae01aaf1eba0415bbad4bfac6a9fc7c9a0))


### Dependencies

* **deps:** move the charm stack to v2 ([59c4481](https://github.com/Heliopsy/tix/commit/59c44819f4d76f4aa0d6f9a1c5341cbb406367a3))


### Documentation

* **theming:** say how colour depth is resolved, and what changed ([e1ac251](https://github.com/Heliopsy/tix/commit/e1ac2516b1c432643bde8cdb1a18dcbca4e4a2a1))

## [0.7.0](https://github.com/Heliopsy/tix/compare/v0.6.0...v0.7.0) (2026-09-27)


### Features

* **config:** make page size configurable per surface ([2bb66dd](https://github.com/Heliopsy/tix/commit/2bb66dd1ae854080856a5e90c97925dd85ceefa4))
* **tui:** add an optional selection pulse ([e0c1b9b](https://github.com/Heliopsy/tix/commit/e0c1b9bdc8e5a48819a908446bc3a6e73a9885e5))


### Bug Fixes

* **ci:** attest the digests the registry actually holds ([9092718](https://github.com/Heliopsy/tix/commit/90927182e45bbf194c3c25403017158d59f154ad))
* **ci:** stop rebuilding a release that is already published ([8b4780c](https://github.com/Heliopsy/tix/commit/8b4780c0d4dc465e65dff1b8c8063299f98c9f77))

## [0.6.0](https://github.com/Heliopsy/tix/compare/v0.5.0...v0.6.0) (2026-09-26)


### Features

* **ci:** publish a container image, and stop shipping a release nobody can download ([b14332b](https://github.com/Heliopsy/tix/commit/b14332b19d2fe5b4fac7c59daba2baf908015f06))
* **tui:** a project screen, and the definitions a project runs on ([00a014b](https://github.com/Heliopsy/tix/commit/00a014b9e99618b07b70b067273a884adf5c6341))
* **tui:** confirm before destroying, and answer a form instead of guessing ([9ce30a7](https://github.com/Heliopsy/tix/commit/9ce30a7b6518da03d487b978ecc441ce636678cb))
* **tui:** history, artifacts, restoring a task, and a directory to assign from ([d6eb189](https://github.com/Heliopsy/tix/commit/d6eb189fc670525829b61d96c487cc815df61f4d))
* **tui:** make the settings screen worth opening ([6fd7de6](https://github.com/Heliopsy/tix/commit/6fd7de610b711d7d7d9eaca73723a3b0f4d60c25))
* **tui:** offer a reader the views their permissions reach ([924d4a3](https://github.com/Heliopsy/tix/commit/924d4a3e618644587488579b60476530d3efe1c2))


### Bug Fixes

* **config:** honour the keys the documentation promises ([17e534c](https://github.com/Heliopsy/tix/commit/17e534cbe41bba04c8b9507415662b6da3b713be))
* **deps:** declare pflag, which a test now imports directly ([27735b7](https://github.com/Heliopsy/tix/commit/27735b7eee24bd64f142e4852e323895591a2d6b))
* **server:** take the live cursor before the connection is acknowledged ([6b7c445](https://github.com/Heliopsy/tix/commit/6b7c4453817a9f293f88dd1efc288213ead629f8))
* **sshd:** spend no capacity on a key that has not been identified ([d774242](https://github.com/Heliopsy/tix/commit/d774242356e8dd4549a06f32382be31ad6a17607))
* **web:** label the value a reader has to copy, and give the history its width ([bfe386d](https://github.com/Heliopsy/tix/commit/bfe386d1595d6927430d638427f6aff7d152c892))

## [0.5.0](https://github.com/Heliopsy/tix/compare/v0.4.0...v0.5.0) (2026-09-25)


### Features

* **demo:** seed a demo that can be signed in to, and an abandoned claim worth showing ([62c4eed](https://github.com/Heliopsy/tix/commit/62c4eed14a9ffd6c5ef2ef3edb4731ad4b226c24))
* seed a backlog worth looking at, and render durations for a reader ([457d1f0](https://github.com/Heliopsy/tix/commit/457d1f0f6ce70cd43ac5f13b2d1428bcb38c06c7))
* **web:** make the list usable, and stop the interface lying about state ([25d0995](https://github.com/Heliopsy/tix/commit/25d0995e4e7245c9f92a56ca94ab4ee822e7f2fd))
* **web:** rows settle towards the row that was acted on ([d325749](https://github.com/Heliopsy/tix/commit/d3257494e05bc4f3e41054ca989f70f77da759cf))


### Bug Fixes

* animate one tick, and stop sync losing its own state ([978801e](https://github.com/Heliopsy/tix/commit/978801e5be8aba452b1a0c66ebd58d8479fe2f3f))
* **cli:** one duration vocabulary, and a failed listing that writes nothing ([7e5a238](https://github.com/Heliopsy/tix/commit/7e5a23828edb73d93f55cb71ed0c78f5d80c2fa9))
* **demo:** spread completions the way work actually lands ([177ba42](https://github.com/Heliopsy/tix/commit/177ba420ed2c08cc7651505c5a3670b11069119c))
* **service:** refuse a filter term that names nothing ([25f4d5f](https://github.com/Heliopsy/tix/commit/25f4d5ff0bdf9d3b759c5337b09d795aa2b49172))
* **store:** record that a claim expired, and translate ALTER TABLE on postgres ([d4a6e43](https://github.com/Heliopsy/tix/commit/d4a6e43bef306351b170bc86e61390a987bfe696))
* **web:** a real pager, a column cookie that survives a new column, and a badge you can see ([10151cc](https://github.com/Heliopsy/tix/commit/10151ccadd9f85b6bf41f8de82f796c9983b4f33))
* **web:** keep the reader's place when a form re-renders its own page ([e4634b3](https://github.com/Heliopsy/tix/commit/e4634b3cc8e9d0df27472496e287048a5e373880))
* **web:** make a tenant's accent survive the dark scheme ([b0163e0](https://github.com/Heliopsy/tix/commit/b0163e07eb8e0fa3ba521e9c79ff9699a2a32a96))
* **web:** make the statistics filter a row, not two full-width dropdowns ([cb28b85](https://github.com/Heliopsy/tix/commit/cb28b85b819bfccf5a358d79f9263b83712bf604))
* **web:** name the listing for what it shows, and write durations the way they are read ([348d249](https://github.com/Heliopsy/tix/commit/348d24926f570ab6eefa6a13e89603550b5c46e4))
* **web:** swap only the ticked row, not the whole page ([cda1902](https://github.com/Heliopsy/tix/commit/cda1902d105c78fdc5366b774d1cb523324faefd))
* **web:** ticking a task no longer moves the page ([fdfa1d9](https://github.com/Heliopsy/tix/commit/fdfa1d995c8db14ec08d58463ac97ad7664ed1a1))

## [0.4.0](https://github.com/Heliopsy/tix/compare/v0.3.0...v0.4.0) (2026-09-25)


### Features

* **cli:** tix update, replacing this binary with a published release ([53a7d13](https://github.com/Heliopsy/tix/commit/53a7d13443e7f84ebda77cb523f969067dec7b7b))

## [0.3.0](https://github.com/Heliopsy/tix/compare/v0.2.0...v0.3.0) (2026-09-24)


### Features

* **core:** a theme a tenant can name, and completion that installs itself ([343af15](https://github.com/Heliopsy/tix/commit/343af15744ee4ae1fc43982e0781a9c0c3a6bdf0))
* **query:** negation and weak matching, a resumable watch, and tenant switching ([dabfb2d](https://github.com/Heliopsy/tix/commit/dabfb2d3026f1c8339423f2b99b8608ba82ae841))
* statistics on every surface, and a theme that reaches all of them ([65261dd](https://github.com/Heliopsy/tix/commit/65261ddae0f688ea4b5f32fbcdba5dbffba31d4c))
* **tui:** say which claimed cards are yours ([ac60743](https://github.com/Heliopsy/tix/commit/ac607439e024d79999a0ff86d11f674a7e2526e8))
* **tui:** switch tenant without leaving, and filter the activity tail ([2c65c19](https://github.com/Heliopsy/tix/commit/2c65c19ea937fd3a4a34157c8ab525a95b478dca))
* **web:** make import and export one screen that says what it does ([2d4c534](https://github.com/Heliopsy/tix/commit/2d4c5344eafa47f571a137d7e2416f0a56d26690))
* **web:** make the screens people actually use less embarrassing ([e6685e0](https://github.com/Heliopsy/tix/commit/e6685e065bb0d633344156dfac98201f8bd80fa7))
* **web:** say what sync does, and show what it has done ([8c2e1a1](https://github.com/Heliopsy/tix/commit/8c2e1a17d80e9f89cc3c59703dfbb2ad7b14358e))
* **web:** show the running version, and say when a newer one exists ([9e1bc55](https://github.com/Heliopsy/tix/commit/9e1bc55b47e110a2ada78bae83ccbf8a25eda131))
* **web:** show what sits under a tenant ([2d3daca](https://github.com/Heliopsy/tix/commit/2d3dacaa346607f71a9c201873be5c2fdaff4ee2))


### Bug Fixes

* **ci:** make the parity gate actually run the parity tests ([4b0abfd](https://github.com/Heliopsy/tix/commit/4b0abfd12c586c3d5ae3d6cedec130d2ceda3e83))
* **ci:** unchecked writes in the stats table, and two markdown lint errors ([e612d98](https://github.com/Heliopsy/tix/commit/e612d981ae3f386d427928d6994db8db63650d2d))
* **web:** one filter parser, so the browser stops answering a different question ([babb4b1](https://github.com/Heliopsy/tix/commit/babb4b1147669cc4eeefb28ca0e51347acb63a7a))

## [0.2.0](https://github.com/Heliopsy/tix/compare/v0.1.0...v0.2.0) (2026-09-23)


### Features

* **log:** give logs somewhere to go and a size to stay under ([dbdb337](https://github.com/Heliopsy/tix/commit/dbdb337436f56b8941a9c2af97ae071329cadb36))


### Bug Fixes

* report a real version from go install, and keep fork code off our runner ([343eda8](https://github.com/Heliopsy/tix/commit/343eda8b7b22a4d076d7c00f7bea4d03be0db7df))

## 0.1.0 (2026-09-23)


### ⚠ BREAKING CHANGES

* **ssh:** `tix ssh` now serves enrolled keys by default. The sandbox that provisioned an ephemeral tenant for any key is behind `--demo` (`ssh.demo`, `TIX_SSH_DEMO`). Add `--demo` to keep the old behaviour; otherwise enrol keys with `tix user key add --actor <handle>`.

### Features

* bootstrap tix with full v1 specification ([2a39f1f](https://github.com/Heliopsy/tix/commit/2a39f1fc342b909a83458cf646ddb6ce42bde735))
* **bundle:** share workflows, fields, tags and templates between installs ([eec6217](https://github.com/Heliopsy/tix/commit/eec6217bb439fa0906cc2559606cd8bfaa084c50))
* **cli:** colour the output by default, with a way to turn it off ([4440ced](https://github.com/Heliopsy/tix/commit/4440cedf431a27ab885bd7679176cb6d03ce69ba))
* **clock,id:** add the injectable time source and identifier generator ([ad93275](https://github.com/Heliopsy/tix/commit/ad93275583a6b200e964c826440e95b560530f6b))
* close the wave seven gaps ([f48d4da](https://github.com/Heliopsy/tix/commit/f48d4da99cfca02fed23389e681c477aadbc2ae5))
* **core,output:** make bulk paths streamable ([2cabf06](https://github.com/Heliopsy/tix/commit/2cabf06b914111b7548c22c2d95611571119f36b))
* **core:** add domain error taxonomy ([8f8eb6a](https://github.com/Heliopsy/tix/commit/8f8eb6a3ec989b4037376de96e8297b8de2c538a))
* **core:** add the domain model and Service contract ([448086d](https://github.com/Heliopsy/tix/commit/448086df0faaa072d8a6f9a53b05f7e7d56b2ac2))
* **core:** define the component-sharing contract ([1b121df](https://github.com/Heliopsy/tix/commit/1b121df25fc5b568d4acd9a88c702bd4aafde306))
* **httpapi:** add the shared wire contract ([fc73cba](https://github.com/Heliopsy/tix/commit/fc73cbab45ed0b7eddd089309113d41247995c2c))
* **httpapi:** add the web mount seam ([6942632](https://github.com/Heliopsy/tix/commit/6942632c87804d91f33f9f1bcf7cd35b95917c78))
* implement Wave 2 (config, output, authz, auth, sqlite store) ([f68eed3](https://github.com/Heliopsy/tix/commit/f68eed3f4f31bdc42d242dbc83111e0f1bbc8b24))
* implement Wave 4 and rename labels to tags ([0c22a6b](https://github.com/Heliopsy/tix/commit/0c22a6b9f3a521f59df4c959f47fd97ebb6ef6e0))
* implement Wave 5 (web UI, TUI, Postgres, transfer, external sync) ([5271a1c](https://github.com/Heliopsy/tix/commit/5271a1c7e1bc9c165a447b58cc8be57fa03fd654))
* make the shipped features work, and the web interface usable ([4e92a78](https://github.com/Heliopsy/tix/commit/4e92a78042f43f28978d37801f98a27a38842f30))
* move to heliopsy, name people instead of identifiers, and settle the interface ([41dc15d](https://github.com/Heliopsy/tix/commit/41dc15d4e7ed6f64825b121dd8b3cd3afba0e818))
* **output:** configurable date format and timezone ([1dec83f](https://github.com/Heliopsy/tix/commit/1dec83ff8152df4970f8cfb7df44da3b89053234))
* **project:** give projects a colour and an icon ([564c72e](https://github.com/Heliopsy/tix/commit/564c72eefe993e849991d82406f41be4939e364f))
* revoke credentials on account removal, and spec component sharing ([dbfbf46](https://github.com/Heliopsy/tix/commit/dbfbf464d44a82721bb35fe72971521081a42a9d))
* **server:** mount the WebSocket event stream ([3d0bbb6](https://github.com/Heliopsy/tix/commit/3d0bbb6b4f5be313345844cef593afc831801c28))
* **service,outbox:** add the service core, audit capture and event outbox ([34e37db](https://github.com/Heliopsy/tix/commit/34e37dba7e47aa9c3101ce30a3e6d142a6797bc9))
* **service:** implement user, session, token and webhook management ([2d6f3bb](https://github.com/Heliopsy/tix/commit/2d6f3bb69cf437b44ab2d623cb823ed70d3b050a))
* **service:** implement Wave 3, the service layer ([a085b71](https://github.com/Heliopsy/tix/commit/a085b71fb73d711ed283cc6b574e89670147d9ac))
* **ssh:** enrol real keys, and see who is connected ([4f0a39f](https://github.com/Heliopsy/tix/commit/4f0a39f82551d12bfad8b1e62647856e32e3c3aa))
* **ssh:** serve the terminal interface over ssh ([bd6409f](https://github.com/Heliopsy/tix/commit/bd6409f028fae711795b481fccfee40ed3c6d84a))
* **ssh:** session limits, keepalive and configurable listener ([fecbb93](https://github.com/Heliopsy/tix/commit/fecbb933b27f8809e3a6f47299d09c814f22c8b7))
* **store:** add the persistence contract, scoped query builder and schema ([29ac190](https://github.com/Heliopsy/tix/commit/29ac1904ae5b63cc19644c95415a08b4a1549358))
* **store:** refuse a database on a network filesystem ([2e12b7e](https://github.com/Heliopsy/tix/commit/2e12b7e9978886868e6c9338daf30cb3c1eda500))
* **task:** delete a subtree with cascade instead of refusing ([3c58f18](https://github.com/Heliopsy/tix/commit/3c58f1897d16773bd46cc1518f29e3a43611baea))
* **tasks:** sort by urgency, priority then deadline, by default ([13ad657](https://github.com/Heliopsy/tix/commit/13ad657b2ec99aaae956e11e818c25b70c170d48))
* **tui:** rebuild the terminal interface ([035dab4](https://github.com/Heliopsy/tix/commit/035dab4576b508d07e7740d23200fa4920b8c18f))
* **web:** a real board, a settings page, and readable history ([2dc15f2](https://github.com/Heliopsy/tix/commit/2dc15f2e950d9e37a547bdef92b428b0e957e841))
* **web:** add a low contrast scheme and show the task identifier ([52218a8](https://github.com/Heliopsy/tix/commit/52218a83baefe5df5fc9d18da87c5d3120d9df8c))
* **web:** draw the tick properly and give the list a voice ([31c1afa](https://github.com/Heliopsy/tix/commit/31c1afac83d25098803a2f923b39ef2a60277889))
* **web:** keyboard shortcuts, readable history, and colour fixes ([7546847](https://github.com/Heliopsy/tix/commit/7546847c8b48b0d70b3688bd3dc3a4bdb98500c3))
* **web:** let each listing show the columns its reader wants ([55cddec](https://github.com/Heliopsy/tix/commit/55cddec3e87b372b7bce2526f569e1e2de779121))
* **web:** rebuild the browser interface around a usable layout ([59e0450](https://github.com/Heliopsy/tix/commit/59e0450aaef5415ea9f95cd4ff76cd285fc04e13))


### Bug Fixes

* add the ResolveDomain route and align the output format lists ([d27372e](https://github.com/Heliopsy/tix/commit/d27372e25cca97235ccce5be954905e5acaa83db))
* **auth,ci:** resolve the security scan findings ([e2e7033](https://github.com/Heliopsy/tix/commit/e2e70330740c8e7824dfb2656117c7b62cb6ca4f))
* **auth:** let a signed-in browser actually reach its pages ([03927bf](https://github.com/Heliopsy/tix/commit/03927bf435b41fbb975e4e1b87c60210223ee56e))
* carry project appearance everywhere, and bring the docs up to date ([b8163fb](https://github.com/Heliopsy/tix/commit/b8163fb05c6f86aed97743b05b4bad9b6e11acc0))
* **ci:** make every lint gate pass, and fix the glob that was hiding findings ([987854f](https://github.com/Heliopsy/tix/commit/987854fc06bb324712bb8acbf59727bbccdc34ca))
* **ci:** make the pipeline green on a private repository ([d8962aa](https://github.com/Heliopsy/tix/commit/d8962aac954d77a3af0cc37b5d3f6249ca8a2b3a))
* close the three findings the linter caught ([6616e8f](https://github.com/Heliopsy/tix/commit/6616e8fc0cbeac3846ab82e63de8555603328c11))
* **container:** use the numeric distroless uid ([2f21af2](https://github.com/Heliopsy/tix/commit/2f21af2557b2d2c5d15fc39197ec865ad3b72847))
* **events:** stop the stream handing administrative detail to any subscriber ([38e7349](https://github.com/Heliopsy/tix/commit/38e7349862803ba2839252181ea3f6e8821c34b7))
* give three vocabularies one owner each ([e520586](https://github.com/Heliopsy/tix/commit/e5205865e63150655c05fc1e8ccdee5f8e4cd9ed))
* honour retention configuration, the drain mode, and show a new secret ([33110fb](https://github.com/Heliopsy/tix/commit/33110fb97cc16090d4e6c0280dd405fc1da859a7))
* let the database wait, and let CI run the checks it has ([0b353da](https://github.com/Heliopsy/tix/commit/0b353dac85d923304b6c233347dec674cbce55f5))
* make a connect test hermetic and quiet gosec on outgoing cookies ([eccec06](https://github.com/Heliopsy/tix/commit/eccec065c372dddcb47c8bf6c89f9858fbe7aebc))
* **output:** use reflect.Pointer rather than the deprecated alias ([b955505](https://github.com/Heliopsy/tix/commit/b955505d5770ab9c8a6b66c5362fabfdc4d64734))
* **security:** close cross-tenant, lifecycle and concurrency defects ([a0c78eb](https://github.com/Heliopsy/tix/commit/a0c78eb91283100cff234bbe386929418025545f))
* **service:** refuse forged targets, cycles and silent data loss ([37d4195](https://github.com/Heliopsy/tix/commit/37d419547644284790366737c5d98acf6dcffed0))
* **spec,build:** tidy blank lines and widen just check ([f8a120f](https://github.com/Heliopsy/tix/commit/f8a120fcf0cee0e3a66997127066502a3ebc4c68))
* **storeloc:** an octal escape above 0377 is not one byte ([2b049d4](https://github.com/Heliopsy/tix/commit/2b049d4a3f565e9afdc1cdf2231026a575fc3d38))
* **store:** reject renewing or releasing an expired lease ([0688cce](https://github.com/Heliopsy/tix/commit/0688cce71da551e3ec81bb0bcec3c084efcd0854))
* **transfer:** stop import losing and resurrecting work ([e6db342](https://github.com/Heliopsy/tix/commit/e6db342e20f9535a2772b20053e0dd6e3697d320))
* **tui:** advertise the action that opens a task ([333954f](https://github.com/Heliopsy/tix/commit/333954f92bda9baf9d8c602ae1b02bd1dca42de3))
* **web,service:** close an open redirect and two flaky tests ([b9a0124](https://github.com/Heliopsy/tix/commit/b9a01245c174aa6b0e981bf745549cb06a7118f7))
* **web:** make the preference buttons actually change the page ([2fa5c11](https://github.com/Heliopsy/tix/commit/2fa5c11f513ad87e7d4af34da5ae61f330f8c418))
* **web:** make the tick a toggle, and fix the dark palette ([9203ddc](https://github.com/Heliopsy/tix/commit/9203ddc466a996c29dea3932b8219b4a06c94caa))


### Dependencies

* add install-local recipe ([938b5ed](https://github.com/Heliopsy/tix/commit/938b5ed2e87a505e34e4c4cda2918b2e1e989003))
* move everything to latest, pinned exact ([e120e76](https://github.com/Heliopsy/tix/commit/e120e764019d0b5797ec0d81eebd6667f13aecc0))
* run the gate tools in a container again, where there is one ([c67df2c](https://github.com/Heliopsy/tix/commit/c67df2c628e1235745c5c4ee5f6fbd6d1b695f86))


### Documentation

* describe the status a first release actually has ([7a290b4](https://github.com/Heliopsy/tix/commit/7a290b436dfc59a5684aa79146b8575c9769ce06))
