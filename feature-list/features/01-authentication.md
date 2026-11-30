# Authentication

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| AUTH-01 | **Email registration.** Customer creates an account with name, email and password. | U | P0 | Duplicate email is rejected with a localized message. Password under 8 characters is rejected. New account gets the Customer role only. | None |
| AUTH-02 | **Email login.** Sign in with email and password. | U, A, S | P0 | Wrong credentials give one generic error. Deactivated accounts are refused. User lands on the home page for their role. | AUTH-01 |
| AUTH-03 | **Logout.** End the session. | U, A, S | P0 | Session is invalid after logout. Protected pages redirect to login. | AUTH-02 |
| AUTH-04 | **Google OAuth.** Sign in or sign up with a Google account. | U | P0 | First sign-in creates a Customer account. An existing account with the same email is linked, and its old password is invalidated. Denied consent returns to login with a message. Staff and Admin accounts cannot be created or entered this way. | AUTH-06 |
| AUTH-05 | **Password recovery.** Request a reset link by email and set a new password. | U, A, S | P0 | Response is identical whether or not the email exists. Link is single-use and expires in 30 minutes. Existing sessions end after reset. | AUTH-01 |
| AUTH-06 | **Role-based access control.** Every page and action is limited to permitted roles. | U, A, S | P0 | A wrong-role request is refused server-side, not just hidden in the UI. Navigation shows only permitted modules. | AUTH-02 |
| AUTH-07 | **Session persistence and expiry.** Stay signed in across refreshes; expire safely. | U, A, S | P0 | Refresh keeps the session. After expiry the user is sent to login and then back to the intended page. | AUTH-02 |

Simplified approach: Google sign-in is for customers only, with automatic linking by matching email. Password recovery emails go through a sandbox or test mail service.
