# Tasks

- [ ] `auth.signup.{mode,tenant,role,domains}` in `internal/config`, defaults, validation and `tix serve` flags
- [ ] Config tests: defaults, environment, file, flags, every refusal
- [ ] `core.SignUpPolicy`, `SignUpInput` with field validation, `SignUpReceipt`, `sign_up` in `SignInOptions`
- [ ] `service.WithSignUp` wired from configuration in `internal/connect`
- [ ] `(*Local).SignUp`: availability, validation, domain check, uniform answer, free handle, audit, account log
- [ ] Service tests: off, other tenant, password sign-in off, role ceiling, forged role, taken address and
      handle, domains, audit entry, sign-in afterwards, one membership only
- [ ] `POST /api/v1/auth/signup`, public, with its own throttle; client method
- [ ] HTTP tests: 404 when off, 200 uniform, 400 with field, 429 with `Retry-After`
- [ ] Capability registry entry with CLI, HTTP and web bindings, TUI and SSH exemptions; regenerate OpenAPI
- [ ] `tix signup` with tests
- [ ] `/signup` page, link on sign-in, notice after, People screen note; strings in every language
- [ ] Web tests: off (link, GET, POST), happy path then sign-in, forged role, uniform duplicate, field
      errors visible, CSRF, throttle via the API router
- [ ] `signup_address_taken` refusal reason
- [ ] Docs: deployment, configuration, api, web-ui, CLI reference, skill
