# Backend Technical Overview & Handover

This document summarizes the changes made to the registration flow and the assumed database schema used by the frontend.

## 1. Authentication Flow

The system now follows a three-step registration and onboarding process:

1.  **Registration (`POST /api/auth/register`)**
    *   **Body**: `{ "name", "email", "password", "phone" }`
    *   **Logic**: Creates a user with `status = 'pending'` and `id_role = 2` (Default User). Password is hashed using Bcrypt.
2.  **OTP Verification (`POST /api/auth/verify-otp`)**
    *   **Body**: `{ "email", "otp" }`
    *   **Logic**: Validates OTP (currently hardcoded as `123456` for dev). If valid, sets `status = 'active'` and returns a JWT token.
3.  **Onboarding / Company Profile (`POST /api/companies`)**
    *   **Protected**: Requires `Authorization: Bearer <token>`.
    *   **Body**: `{ "name", "address", "contact", "company_type" }`
    *   **Logic**: Creates a new company record. Sets the authenticated user as the `owner_id` and automatically assigns them `id_role = 1` (Admin) for that company.

---

## 2. Database Schema (MySQL)

### Table: `users`
| Column | Type | Notes |
| :--- | :--- | :--- |
| `id_user` | INT PK AI | |
| `id_company`| INT FK | Nullable (until onboarding complete) |
| `id_role` | INT FK | Default 2 (Member), promoted to 1 (Admin) on company creation |
| `name` | VARCHAR | |
| `email` | VARCHAR | Unique |
| `password` | VARCHAR | Bcrypt hash |
| `status` | ENUM | 'pending', 'active', 'inactive' |
| `phone` | VARCHAR | |

### Table: `companies`
| Column | Type | Notes |
| :--- | :--- | :--- |
| `id_company`| INT PK AI | |
| `owner_id` | INT FK | Links to `users.id_user` |
| `name` | VARCHAR | |
| `status` | VARCHAR | Default 'active' |
| `address` | TEXT | |
| `contact` | VARCHAR | |
| `company_type`| VARCHAR | |

---

## 3. Middleware Changes

*   **`AuthRequired`**: Validates the JWT in the `Authorization` header and populates `c.Locals("user_id")`, `c.Locals("company_id")`, and `c.Locals("role_id")`.
*   **Issues Found**: "Missing or malformed JWT" error occurs if the header is empty or missing. Ensure the frontend is correctly passing the token returned from the Verify-OTP step.

## 4. Required Backend Actions

1.  **OTP Service**: Replace the hardcoded `123456` with a real OTP generation and email/SMS service.
2.  **Role Promotion**: Ensure that when `POST /companies` is successful, the user's `id_role` is updated to `1` in the database to grant them admin privileges immediately.
