# Tasks

## 1. i18n Command Redesign

- [x] 1.1 Create structured i18n yaml format where placeholder values are English translations and verify format correctness
- [x] 1.2 Implement LLM translation fallback to use English translation when needed and verify behavior
- [x] 1.3 Add validation to ensure missing translations default to English and verify correctness
- [x] 1.4 Write unit tests for the i18n command redesign and verify test coverage
- [x] 1.5 Update CI pipeline to run i18n validation and structured yaml checks
- [ ] 1.6 Locate any 'legacy default' translation entries and replace them with English translations and verify the replacement

## 2. Internationalization Setup

- [ ] 2.1 Add `help` namespace to i18n locale files and verify schema with `make i18n`
- [ ] 2.2 Update help page template to use localized strings and verify rendering with local test

## 3. Translation Content Creation

- [ ] 3.1 Create `en.yaml` entries for help page translations and verify file format with `make i18n`
- [ ] 3.2 Add Spanish (`es.yaml`) translations for help page and verify validation
- [ ] 3.3 Add Portuguese (`pt.yaml`) translations for help page and verify validation

## 4. Implementation

- [ ] 4.1 Modify help page rendering to load translations based on locale and verify behavior with unit test
- [ ] 4.2 Add fallback to English translations when locale is missing and verify fallback behavior with test
- [ ] 4.3 Update CI pipeline to run translation validation and verify pipeline passes

## 5. Verification

- [ ] 5.1 Run help page integration test and verify correct language rendering
- [ ] 5.2 Perform manual verification of help page in supported locales