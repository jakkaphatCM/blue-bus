# User Profile

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| PROF-01 | **View and edit profile.** Name, phone and preferred language. | U, A, S | P0 | Changes persist and appear immediately. Email is read-only. Invalid phone is rejected. | AUTH-02 |
| PROF-02 | **Change password.** Set a new password from the profile. | U, A, S | P1 | Current password is required. Google-only accounts can set a first password. Other sessions end after the change. | AUTH-02 |
