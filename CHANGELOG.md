# Changelog

## [1.0.0-rc.22](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.21...mxl-v1.0.0-rc.22) (2026-12-30)


### Features

* **mxl:** dither the 10-bit picture down to 8 bits ([#76](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/76)) ([7a42521](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/7a42521b789c5b7739d9b776e5784371e27bd558))


### Bug Fixes

* **mxl:** write the flow's colours into the H.264 stream ([#75](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/75)) ([57291cc](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/57291cc54323743947cfc443217a647f3102c5f2))


### Build System

* **image:** ship license texts of the binary's components ([#73](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/73)) ([3915875](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/39158751cfe5f3a28f33b0c39a880430afea13c8))

## [1.0.0-rc.21](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.20...mxl-v1.0.0-rc.21) (2026-12-16)


### Dependencies

* move onto go-mxl 1.1.0-rc.21 ([#71](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/71)) ([dd607ed](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/dd607ed977ed803d5e969df2d48f08a3ca3a08bc))


### Build System

* **deps:** bump github.com/pion/dtls/v3 from 3.1.5 to 3.1.14 ([#68](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/68)) ([4333914](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/43339142da1173222569d30ca44dbdc0ad1eb3ca))


### Continuous Integration

* release with the DMF Access app token ([#70](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/70)) ([0deb521](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/0deb52134c6342c60b0bb2f13f3176d2e20fdbbe))
* retry the rpicamera download and raise the e2e timeout ([#72](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/72)) ([3e08fcd](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/3e08fcd7e33666e3ffba2a32a10f9c82d98d1969))

## [1.0.0-rc.20](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.19...mxl-v1.0.0-rc.20) (2026-12-03)


### Continuous Integration

* keep an SBOM per image and gate on fixable HIGH and CRITICAL ([#65](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/65)) ([bc78c0e](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/bc78c0eead5becf21c8374408917e74c8cf9aa28))
* report image vulnerabilities without failing the build ([#66](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/66)) ([b952f90](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/b952f90346389ef8a529028f3466aced9dfb0d2a))

## [1.0.0-rc.19](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.18...mxl-v1.0.0-rc.19) (2026-11-25)


### Bug Fixes

* **mxl:** accept v210 widths that are not a multiple of 6 ([#59](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/59)) ([a177e7c](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/a177e7cd005a990c2fca09a6fb49661865605db2))


### Performance Improvements

* **mxl:** encode previews with sliced threads instead of frame threads ([#61](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/61)) ([c97997a](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/c97997adf4c4a753f9a9964db1adabef7c42dc82))
* **mxl:** read the preview encoder's output as NUT ([#62](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/62)) ([fa2b9e8](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/fa2b9e8a1ba9c54f37bfc61a55e6a831d0680e6c))


### Continuous Integration

* list performance improvements in the changelog ([#63](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/63)) ([c358a38](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/c358a386531d5bf7caaec9a86c5b1aeb1acad55d))

## [1.0.0-rc.18](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.17...mxl-v1.0.0-rc.18) (2026-11-13)


### Dependencies

* **go-mxl:** update go-mxl to v1.1.0-rc.15 ([#57](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/57)) ([6bb46b8](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/6bb46b8ada2dd2c78020da00b0b30362cfe8dae1))

## [1.0.0-rc.17](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.16...mxl-v1.0.0-rc.17) (2026-11-09)


### Dependencies

* move onto go-mxl 1.1.0-rc.14 ([#55](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/55)) ([90b410d](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/90b410d73a40e38817c0e6b0a8ff60a1dda695b9))

## [1.0.0-rc.16](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.15...mxl-v1.0.0-rc.16) (2026-10-31)


### Bug Fixes

* **mxl source:** count the grain after the head as missing ([#53](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/53)) ([9e194e1](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/9e194e13c58370a3b2b2ecf825a8b7c5e0f6d0fb))

## [1.0.0-rc.15](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.14...mxl-v1.0.0-rc.15) (2026-10-31)


### Dependencies

* move onto libmxl-monitoring 0.5.0 ([#51](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/51)) ([6d3635b](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/6d3635bfab114fe60fdb962ee4b1e60c40e27df5))

## [1.0.0-rc.14](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.13...mxl-v1.0.0-rc.14) (2026-10-31)


### Features

* **mxl source:** report what the source reads over OTLP ([#50](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/50)) ([69c3d4b](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/69c3d4b09cc82e23413cf8a0b3ae10d45594bd3d))


### Continuous Integration

* fail the ffmpeg encoder job when ffmpeg is missing ([#47](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/47)) ([86e99a6](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/86e99a63b006f2625b9aaccd405a397afc0e5e5c))

## [1.0.0-rc.13](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.12...mxl-v1.0.0-rc.13) (2026-10-28)


### Bug Fixes

* **mxl source:** hand Opus packets over as they are encoded ([#45](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/45)) ([cd2b058](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/cd2b0586a1b3c8c3f9a03a74c6e8dd92e773fdec))

## [1.0.0-rc.12](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.11...mxl-v1.0.0-rc.12) (2026-10-22)


### Dependencies

* move onto go-mxl 1.1.0-rc.7 ([#42](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/42)) ([fac713e](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/fac713ea2211a7cce961c67abe038345c75b8803))

## [1.0.0-rc.11](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.10...mxl-v1.0.0-rc.11) (2026-10-02)


### Features

* **mxl source:** cap the encoded height and rate of a path ([#40](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/40)) ([9a03f17](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/9a03f174932c4b26391ddb67a07ad42507e7c11c))

## [1.0.0-rc.10](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.9...mxl-v1.0.0-rc.10) (2026-09-07)


### Bug Fixes

* **mxl source:** keep a joined path playing when its audio stops ([#38](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/38)) ([46d6af1](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/46d6af1314192af5b71eb50775d848291a3dc323))

## [1.0.0-rc.9](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.8...mxl-v1.0.0-rc.9) (2026-09-04)


### Bug Fixes

* **mxl source:** play joined flows that cannot be aligned ([#36](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/36)) ([8cf0fa6](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/8cf0fa6e4a0cfad9d5be77364781e8ba60ffc124))

## [1.0.0-rc.8](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.7...mxl-v1.0.0-rc.8) (2026-09-04)


### Bug Fixes

* **mxl source:** align joined tracks on the earlier flow instant ([#34](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/34)) ([a212338](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/a2123387b0ae2b9cfa6e9de1ed1254444d790f51))

## [1.0.0-rc.7](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.6...mxl-v1.0.0-rc.7) (2026-09-03)


### Bug Fixes

* **mxl source:** cap the encoder's frame threading ([#32](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/32)) ([d1763be](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/d1763be8ca356e3f44ca9b4d1cc3e3452c7e18e6))

## [1.0.0-rc.6](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.5...mxl-v1.0.0-rc.6) (2026-08-27)


### Bug Fixes

* **mxl source:** write a joined path with the media it registered ([#30](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/30)) ([6ca8ed2](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/6ca8ed22258fa85049aa1a19273ec8308849be00))

## [1.0.0-rc.5](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.4...mxl-v1.0.0-rc.5) (2026-08-27)


### Bug Fixes

* **mxl source:** state the RTP packetization mode ([#28](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/28)) ([fbb3319](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/fbb331988fdd5a61807cd675541e5b8bef3ae8e5))

## [1.0.0-rc.4](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.3...mxl-v1.0.0-rc.4) (2026-08-26)


### Features

* **mxl source:** publish a video and an audio flow as one path ([#27](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/27)) ([d04aad5](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/d04aad5154e14140d84b6140ec3b1341978bdf38))
* **mxl source:** publish audio flows as Opus ([#26](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/26)) ([09e5a78](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/09e5a786c5d6b6e2f1c53007e0ab5b169f9578e7))


### Bug Fixes

* **mxl source:** derive PTS from the grain index ([#25](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/25)) ([504b934](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/504b934fa689f41e124588267ef42357d864abba))


### Miscellaneous

* merge upstream mediamtx ([#22](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/22)) ([78cdf30](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/78cdf30c3fff15260dfd436177f133b021b255fb))

## [1.0.0-rc.3](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.2...mxl-v1.0.0-rc.3) (2026-08-26)


### Bug Fixes

* **mxl source:** encode at the flow's declared rate ([#21](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/21)) ([b2c16bd](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/b2c16bdc456fb2902ceed0fe2bcf525c88bfd8b5))

## [1.0.0-rc.2](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.1...mxl-v1.0.0-rc.2) (2026-08-04)


### Dependencies

* move onto go-mxl 1.0.0-rc.12 ([#18](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/18)) ([ea74809](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/ea748097f94d3c69a8db2f6afb1d1beb936b750a))

## [1.0.0-rc.1](https://github.com/qvest-digital/dmf-mf-mediamtx/compare/mxl-v1.0.0-rc.0...mxl-v1.0.0-rc.1) (2026-08-03)


### Features

* **mxl source:** diag counters + validity scan + adaptive backoff on invalid grains ([cb3fbaf](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/cb3fbafef5622adb0a968fa66b0b08f7d55eec99))
* **staticsources:** add MXL (Media eXchange Layer) static source ([613c20e](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/613c20ef68c454fa416113a20bf7ade2abe1b35b))


### Bug Fixes

* **ci:** base mxl runtime on libmxl-dev (libmxl:latest 404s) ([a4449a7](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/a4449a7cba3d69e31c26cdfb2837086773ad450c))
* **ci:** build mxl image via go-mxl-builder + binary swap ([9c3a311](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/9c3a3115772d1afc4b754471de0886b00d69a9d3))
* **mxl source:** self-heal when the producer recreates the flow ([8de8c19](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/8de8c198dd401e43d032fb657079e4ae19d1ed1f))
* **mxl source:** self-heal when the producer recreates the flow ([8f32d83](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/8f32d8394518e926e97940f8f9730d056df265ed))
* **mxl source:** watchdog for the pre-start phase — path wedges silently after flow recreation (DMF-397) ([af72775](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/af72775e464ac1f5c3b19ebb06ba324a8c081187))
* **mxl source:** watchdog for the pre-start phase (DMF-397) ([252f93b](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/252f93b1adb60dd45f41cb25c0fec0b66ba297e5))
* **staticsources/mxl:** live consumer behavior — freshest grain + wall-clock PTS ([519eb44](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/519eb449dfad56cf82c6abab2304b2673dbadafb))


### Build System

* **mxl:** build against the go-mxl module directly (rc.9); drop the scratch-branch clone ([0c85dbf](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/0c85dbf2a9c3d7b00f12a664c6c592f46c56c88f))
* **mxl:** drop the now-unused git from the builder (clone is gone) ([c475c02](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/c475c02a8fb327fde6d77d32c9e26656def4582f))
* pin the runtime base by digest ([#14](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/14)) ([9e4e65c](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/9e4e65c08e6790e3fea92620d0df54b52fd94471))


### Continuous Integration

* add a release train ([#16](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/16)) ([e5e1057](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/e5e105747226c47265edd0b85423cea607c776b3))
* build + push mediamtx-mxl image to GHCR on feature branch ([1edef78](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/1edef789d69fd3f68ee597a4b8120b71dda73912))
* build mxl image on feature branch + push to the demo-app package ([3c7ef81](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/3c7ef815d308a15ddb82a467785eddd0bd294683))
* make the default branch green ([#15](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/15)) ([578eca2](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/578eca2fc737fddb5b599fe83604f983101e24bf))
* **mxl:** publish version-tagged images on mxl-v* tags; drop the unused LIBMXL_TAG ([081d127](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/081d1274ee1e43cfb6e12fb91b88acd23810580c))
* **mxl:** validate the build on PRs (build-only, no publish) ([fe84f0f](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/fe84f0f5f87749d6687f2d12f2b735e8ac5a2d4f))
* push mxl image only to qvest-digital/mediamtx-mxl (its own package) ([ecbae64](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/ecbae6487474ff7c5fab8970289a07403f78efdd))


### Miscellaneous

* publish under the renamed repository ([#13](https://github.com/qvest-digital/dmf-mf-mediamtx/issues/13)) ([20c55cd](https://github.com/qvest-digital/dmf-mf-mediamtx/commit/20c55cd6d067613f607a5c319f72c2a41342bae8))
