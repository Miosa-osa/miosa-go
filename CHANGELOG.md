# Changelog

## [2.7.0](https://github.com/Miosa-osa/miosa/compare/go-v2.6.0...go-v2.7.0) (2026-12-07)


### Features

* **sdk:** add CPU tiers, custom sizing, auto_wake, custom computer images, JPEG/batch CUA & write-only env [MIO-1329] ([#124](https://github.com/Miosa-osa/miosa/issues/124)) ([55ca022](https://github.com/Miosa-osa/miosa/commit/55ca022bfc46e430b3dd364c5462d5bee98b06df))
* **sdk:** Computers.Create takes a runtime in the Go SDK [MIO-1340] ([#105](https://github.com/Miosa-osa/miosa/issues/105)) ([c947301](https://github.com/Miosa-osa/miosa/commit/c94730139b455f851ba5fcd6edd8490ecaf97b3b))
* **sdk:** every SDK restarts a running sandbox [MIO-1381] ([#108](https://github.com/Miosa-osa/miosa/issues/108)) ([10620af](https://github.com/Miosa-osa/miosa/commit/10620af7fbc8c5cfe5371601fe8d0f132db3eb13))
* **sdks:** release train — Forge receipt validation, workspace invite CLI, Canvas CLI, Work MCP tools and hardening, contract sync [MIO-969] ([#122](https://github.com/Miosa-osa/miosa/issues/122)) ([5f5536b](https://github.com/Miosa-osa/miosa/commit/5f5536b42e8671707b0453f704becf8fd380acce))
* **sdks:** SOMA parity (voxl, white-label, workload caps, snapshots) [MIO-1329] ([#121](https://github.com/Miosa-osa/miosa/issues/121)) ([cb0a73e](https://github.com/Miosa-osa/miosa/commit/cb0a73e44158bbbabbd347f6b8a826f35eee4ecf))
* **sdks:** unify regional endpoints and direct ephemeral sandbox routing across Python, Go, and CLI [MIO-969] ([#142](https://github.com/Miosa-osa/miosa/issues/142)) ([96fb65d](https://github.com/Miosa-osa/miosa/commit/96fb65d4abd6b201146e136f5b771f22cd1ab221))
* **sdk:** TypeScript API types generated from the public contract ([#21](https://github.com/Miosa-osa/miosa/issues/21)) ([e51161d](https://github.com/Miosa-osa/miosa/commit/e51161dfd0d670e8dcf2ef09b749fbaadaa358ba))


### Bug Fixes

* **cli:** computer stop saves and usually resumes; say so (replaces [#49](https://github.com/Miosa-osa/miosa/issues/49)) ([#52](https://github.com/Miosa-osa/miosa/issues/52)) ([4502394](https://github.com/Miosa-osa/miosa/commit/4502394134a009464a4a189f2697657200cd4f42))
* **sdks:** every SDK reads the real GET /credits/usage response [MIO-664] ([#83](https://github.com/Miosa-osa/miosa/issues/83)) ([333f71f](https://github.com/Miosa-osa/miosa/commit/333f71f72805f0097cb9937d6395cbc7a185199c))
* **sdks:** preserve computer ID on lifecycle updates, fix Node ESM streams, add atomic file mode, and align Go/Elixir/Rust timeouts [MIO-969] ([#130](https://github.com/Miosa-osa/miosa/issues/130)) ([1a1944f](https://github.com/Miosa-osa/miosa/commit/1a1944fadf9f380bf9a391fcb50da0d5f754327a))

## [2.6.0](https://github.com/Miosa-osa/miosa/compare/go-v2.5.1...go-v2.6.0) (2026-12-05)


### Features

* **sdk:** add CPU tiers, custom sizing, auto_wake, custom computer images, JPEG/batch CUA & write-only env [MIO-1329] ([#124](https://github.com/Miosa-osa/miosa/issues/124)) ([55ca022](https://github.com/Miosa-osa/miosa/commit/55ca022bfc46e430b3dd364c5462d5bee98b06df))
* **sdk:** Computers.Create takes a runtime in the Go SDK [MIO-1340] ([#105](https://github.com/Miosa-osa/miosa/issues/105)) ([c947301](https://github.com/Miosa-osa/miosa/commit/c94730139b455f851ba5fcd6edd8490ecaf97b3b))
* **sdk:** every SDK restarts a running sandbox [MIO-1381] ([#108](https://github.com/Miosa-osa/miosa/issues/108)) ([10620af](https://github.com/Miosa-osa/miosa/commit/10620af7fbc8c5cfe5371601fe8d0f132db3eb13))
* **sdks:** release train — Forge receipt validation, workspace invite CLI, Canvas CLI, Work MCP tools and hardening, contract sync [MIO-969] ([#122](https://github.com/Miosa-osa/miosa/issues/122)) ([5f5536b](https://github.com/Miosa-osa/miosa/commit/5f5536b42e8671707b0453f704becf8fd380acce))
* **sdks:** SOMA parity (voxl, white-label, workload caps, snapshots) [MIO-1329] ([#121](https://github.com/Miosa-osa/miosa/issues/121)) ([cb0a73e](https://github.com/Miosa-osa/miosa/commit/cb0a73e44158bbbabbd347f6b8a826f35eee4ecf))
* **sdk:** TypeScript API types generated from the public contract ([#21](https://github.com/Miosa-osa/miosa/issues/21)) ([e51161d](https://github.com/Miosa-osa/miosa/commit/e51161dfd0d670e8dcf2ef09b749fbaadaa358ba))


### Bug Fixes

* **cli:** computer stop saves and usually resumes; say so (replaces [#49](https://github.com/Miosa-osa/miosa/issues/49)) ([#52](https://github.com/Miosa-osa/miosa/issues/52)) ([4502394](https://github.com/Miosa-osa/miosa/commit/4502394134a009464a4a189f2697657200cd4f42))
* **sdks:** every SDK reads the real GET /credits/usage response [MIO-664] ([#83](https://github.com/Miosa-osa/miosa/issues/83)) ([333f71f](https://github.com/Miosa-osa/miosa/commit/333f71f72805f0097cb9937d6395cbc7a185199c))
* **sdks:** preserve computer ID on lifecycle updates, fix Node ESM streams, add atomic file mode, and align Go/Elixir/Rust timeouts [MIO-969] ([#130](https://github.com/Miosa-osa/miosa/issues/130)) ([1a1944f](https://github.com/Miosa-osa/miosa/commit/1a1944fadf9f380bf9a391fcb50da0d5f754327a))

## [2.5.1](https://github.com/Miosa-osa/miosa/compare/go-v2.5.0...go-v2.5.1) (2026-12-05)


### Bug Fixes

* **sdks:** preserve computer ID on lifecycle updates, fix Node ESM streams, add atomic file mode, and align Go/Elixir/Rust timeouts [MIO-969] ([#130](https://github.com/Miosa-osa/miosa/issues/130)) ([1a1944f](https://github.com/Miosa-osa/miosa/commit/1a1944fadf9f380bf9a391fcb50da0d5f754327a))

## [2.5.0](https://github.com/Miosa-osa/miosa/compare/go-v2.4.0...go-v2.5.0) (2026-12-03)


### Features

* **sdk:** add CPU tiers, custom sizing, auto_wake, custom computer images, JPEG/batch CUA & write-only env [MIO-1329] ([#124](https://github.com/Miosa-osa/miosa/issues/124)) ([55ca022](https://github.com/Miosa-osa/miosa/commit/55ca022bfc46e430b3dd364c5462d5bee98b06df))

## [2.4.0](https://github.com/Miosa-osa/miosa/compare/go-v2.3.1...go-v2.4.0) (2026-12-01)


### Features

* **sdk:** Computers.Create takes a runtime in the Go SDK [MIO-1340] ([#105](https://github.com/Miosa-osa/miosa/issues/105)) ([c947301](https://github.com/Miosa-osa/miosa/commit/c94730139b455f851ba5fcd6edd8490ecaf97b3b))
* **sdk:** every SDK restarts a running sandbox [MIO-1381] ([#108](https://github.com/Miosa-osa/miosa/issues/108)) ([10620af](https://github.com/Miosa-osa/miosa/commit/10620af7fbc8c5cfe5371601fe8d0f132db3eb13))
* **sdks:** SOMA parity (voxl, white-label, workload caps, snapshots) [MIO-1329] ([#121](https://github.com/Miosa-osa/miosa/issues/121)) ([cb0a73e](https://github.com/Miosa-osa/miosa/commit/cb0a73e44158bbbabbd347f6b8a826f35eee4ecf))
* **sdk:** TypeScript API types generated from the public contract ([#21](https://github.com/Miosa-osa/miosa/issues/21)) ([e51161d](https://github.com/Miosa-osa/miosa/commit/e51161dfd0d670e8dcf2ef09b749fbaadaa358ba))


### Bug Fixes

* **cli:** computer stop saves and usually resumes; say so (replaces [#49](https://github.com/Miosa-osa/miosa/issues/49)) ([#52](https://github.com/Miosa-osa/miosa/issues/52)) ([4502394](https://github.com/Miosa-osa/miosa/commit/4502394134a009464a4a189f2697657200cd4f42))
* **sdks:** every SDK reads the real GET /credits/usage response [MIO-664] ([#83](https://github.com/Miosa-osa/miosa/issues/83)) ([333f71f](https://github.com/Miosa-osa/miosa/commit/333f71f72805f0097cb9937d6395cbc7a185199c))

## [2.3.1](https://github.com/Miosa-osa/miosa/compare/go-v2.3.0...go-v2.3.1) (2026-11-24)


### Bug Fixes

* **sdks:** every SDK reads the real GET /credits/usage response [MIO-664] ([#83](https://github.com/Miosa-osa/miosa/issues/83)) ([333f71f](https://github.com/Miosa-osa/miosa/commit/333f71f72805f0097cb9937d6395cbc7a185199c))

## [2.3.0](https://github.com/Miosa-osa/miosa/compare/go-v2.2.1...go-v2.3.0) (2026-11-02)


### Features

* **sdk:** TypeScript API types generated from the public contract ([#21](https://github.com/Miosa-osa/miosa/issues/21)) ([e51161d](https://github.com/Miosa-osa/miosa/commit/e51161dfd0d670e8dcf2ef09b749fbaadaa358ba))


### Bug Fixes

* **cli:** computer stop saves and usually resumes; say so (replaces [#49](https://github.com/Miosa-osa/miosa/issues/49)) ([#52](https://github.com/Miosa-osa/miosa/issues/52)) ([4502394](https://github.com/Miosa-osa/miosa/commit/4502394134a009464a4a189f2697657200cd4f42))
