# Localization

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| L10N-01 | **Language switching.** Thai and English from any page. | All | P0 | Switching keeps the user on the same page with form data, hold and timer intact. Choice persists across sessions. | None |
| L10N-02 | **Translated interface.** Labels, buttons, statuses, validation and error messages in both languages. | All | P0 | No untranslated keys or mixed-language screens in customer, staff and admin areas. | L10N-01 |
| L10N-03 | **Date and time formatting.** Locale-appropriate formats. | All | P0 | All times show in Asia/Bangkok. Thai locale uses the Buddhist Era year. A date never shifts by a day between views. | L10N-01 |
| L10N-04 | **Currency formatting.** THB formatted per locale. | All | P0 | Prices are consistent across search, review, payment, ticket and admin. | L10N-01 |
| L10N-05 | **Bilingual station names.** Thai and English names for stations. | U, A | P1 | Search and tickets show the name in the active language, falling back to the other if one is missing. | STN-01 |
| L10N-06 | **Localized PDF labels.** Ticket PDF labels follow the active language. | U | P1 | Downloading in Thai gives Thai labels; in English, English labels. | TKT-04 |

Simplified approach: two fixed languages with translation keys from day one; only station names are bilingual data.
