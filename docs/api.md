# Autograder HTTP API

This document describes the API registered in `handler/router.go`. The development base URL is:

```text
http://localhost:8080/api
```

All request and response bodies are JSON unless noted. Send `Content-Type: application/json` when a request has a body.

## Conventions

### Authentication

The API authenticates with three secure, HTTP-only cookies:

- `access_token` — short-lived JWT used by protected endpoints
- `refresh_token` — rotated by the refresh endpoint
- `session_id` — identifies the server-side session and is required to log out

Login, registration, and password reset set the cookies. Browser clients must use credentials-enabled requests; the frontend's `fetchWithAuth` helper does this and retries once after a `401` by calling the refresh endpoint.

For command-line testing, save and resend cookies:

```sh
curl -c cookies.txt -H "Content-Type: application/json" \
  -d '{"email":"student@example.edu","password":"Example1!"}' \
  http://localhost:8080/api/auth/login

curl -b cookies.txt http://localhost:8080/api/auth/user_name
```

Cookies are marked `Secure`. Use the application's normal browser flow on localhost if a command-line client refuses to retain secure cookies over HTTP.

### Roles

The global roles are `admin`, `instructor`, `assistant`, and `student`. Classroom membership also has a role. In the access descriptions below:

- **Authenticated** means any valid access token.
- **Classroom member** means a non-admin user assigned to the classroom.
- **Classroom staff** means a classroom `instructor` or `assistant`.
- **Classroom instructor** excludes assistants.
- **Admin** is the global administrator role and generally bypasses classroom membership checks.

Authorization is enforced in the service layer. A route being registered without middleware does not make it public.

### IDs, dates, and statuses

IDs are UUID strings. Invalid UUID path or query parameters normally produce `400`, although a few older handlers return `401`.

Date-only fields use `YYYY-MM-DD`. Timestamps use Go's RFC 3339 JSON representation. Token-expiration values returned by the refresh endpoint are Unix milliseconds.

Assignment modes are `draft`, `edit`, and `view`. Programming languages are `python`, `c`, `java`, and `racket`. Submission/run statuses are `running`, `failed`, `partial`, `passed`, and `error`.

### Errors and limits

Most errors have this shape:

```json
{"error":"description"}
```

Simple success messages usually have this shape:

```json
{"message":"description"}
```

Some legacy internal-error paths return a JSON string instead. Clients should primarily use the HTTP status and should not depend on exact error wording.

The server applies a 10 MB request-body limit, gzip compression, permissive development CORS, and an in-memory rate limit of 50 requests per second. Common statuses are:

| Status | Meaning |
| --- | --- |
| `200 OK` | Request completed |
| `201 Created` | Resource created |
| `202 Accepted` | Update accepted |
| `400 Bad Request` | Invalid input, missing permission, or service validation failure |
| `401 Unauthorized` | Missing/invalid access or refresh cookie |
| `413 Request Entity Too Large` | Body exceeds 10 MB |
| `422 Unprocessable Entity` | Request body could not be bound |
| `429 Too Many Requests` | Rate limit exceeded |
| `500 Internal Server Error` | Unexpected application, database, or email failure |

## Endpoint index

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| POST | `/api/auth/invite` | Admin/global instructor | Invite a user |
| POST | `/api/auth/register/:invitationId` | Public with invite token | Register from an invitation |
| POST | `/api/auth/login` | Public | Start a session |
| POST | `/api/auth/logout` | Session cookie | End a session |
| POST | `/api/auth/password` | Public or authenticated | Request a password reset |
| POST | `/api/auth/reset_password/:requestId` | Public with reset token | Reset a password |
| GET | `/api/auth/reset_password/:requestId/valid` | Public | Validate a reset link |
| POST | `/api/auth/refresh` | Refresh cookie | Rotate tokens |
| PUT | `/api/auth/:room_id/user` | Admin/global instructor | Add/invite classroom users |
| PUT | `/api/auth/user_info` | Authenticated | Edit user profile |
| GET | `/api/auth/valid_login` | Public | Test the access cookie |
| GET | `/api/auth/invite/:invite_id/valid` | Public | Validate an invitation |
| GET | `/api/auth/user_name` | Authenticated | Get the current profile |
| GET | `/api/auth/role` | Authenticated | Get the global role |
| GET | `/api/classroom/all` | Authenticated | List the user's classrooms |
| POST | `/api/classroom` | Admin/global instructor | Create a classroom |
| GET | `/api/classroom/:room_id` | Member/admin | Get a classroom |
| PATCH | `/api/classroom/edit/:room_id` | Classroom instructor/admin | Edit a classroom |
| DELETE | `/api/classroom/delete/:room_id` | Classroom instructor/admin | Delete a classroom |
| GET | `/api/classroom/:room_id/view_assignments` | Member/admin | Get student-visible assignments |
| GET | `/api/classroom/:room_id/verbose_assignments` | Classroom staff/admin | Get full assignments |
| POST | `/api/classroom/:room_id/verbose_assignments` | Classroom staff/admin | Upsert assignments |
| GET | `/api/classroom/:room_id/students` | Classroom staff/admin | List classroom users |
| POST | `/api/classroom/:room_id/students` | Classroom staff/admin | Add or update classroom users |
| DELETE | `/api/classroom/:room_id/student` | Classroom staff/admin | Remove a classroom user |
| DELETE | `/api/classroom/assignment/:assignment_id` | Classroom instructor/admin | Delete an assignment |
| DELETE | `/api/classroom/question/:question_id` | Classroom instructor/admin | Delete a question |
| DELETE | `/api/classroom/testcase/:testcase_id` | Classroom instructor/admin | Delete a test case |
| GET | `/api/classroom/assignment/:assignment_id` | Member/admin | Get one assignment |
| POST | `/api/classroom/question/:question_id/submission` | Authenticated | Save code |
| POST | `/api/classroom/verbose_questions` | Classroom staff/admin | Upsert questions |
| GET | `/api/classroom/role/:room_id` | Authenticated | Get the effective classroom role |
| GET | `/api/classroom/:room_id/grades` | Classroom staff/admin | Get classroom averages |
| GET | `/api/classroom/:room_id/question/:question_id/grades` | Classroom staff/admin | Get question grades |
| GET | `/api/classroom/:room_id/submission/:submission_id` | Classroom staff/admin | Get submission details |
| GET | `/api/classroom/:room_id/assignment/:assignment_id/student/:student_id` | Classroom staff/admin | Get a student's assignment grades |
| PATCH | `/api/classroom/:room_id/grades` | Classroom staff/admin | Apply manual grades |
| POST | `/api/grader/question/:question_id` | Authenticated | Start grading |
| GET | `/api/grader/question/:question_id/submissions/history` | Classroom staff/admin | Get attempt history |
| POST | `/api/grader/submissions/status` | Authenticated | Poll submission statuses |
| POST | `/api/grader/question/:question_id/solution/run` | Classroom staff/admin | Run solution tests |
| GET | `/api/grader/solution/run/:run_id` | Classroom staff/admin | Poll a solution run |

## Shared resource shapes

Examples omit some generated timestamps only where the endpoint description explicitly says it returns the full resource.

### Classroom

```json
{
  "id": "11111111-1111-4111-8111-111111111111",
  "name": "CS 101",
  "created_at": "2026-11-04T15:00:00Z",
  "updated_at": "2026-11-04T15:00:00Z",
  "start_date": "2026-08-24",
  "end_date": "2026-12-11",
  "course_code": "CS-101",
  "course_description": "Introduction to programming",
  "banner_image_index": 1
}
```

For create/edit requests, `name` is required. `id` is optional on create; the server generates it when omitted.

### Assignment and question

```json
{
  "id": "22222222-2222-4222-8222-222222222222",
  "classroom_id": "11111111-1111-4111-8111-111111111111",
  "name": "Functions",
  "description": "Practice defining functions.",
  "assignment_mode": "view",
  "due_at": "2026-11-15",
  "created_at": "2026-11-04T15:00:00Z",
  "updated_at": "2026-11-04T15:00:00Z",
  "sort_index": 0,
  "questions": [
    {
      "id": "33333333-3333-4333-8333-333333333333",
      "assignment_id": "22222222-2222-4222-8222-222222222222",
      "header": "Square",
      "body": "Return the square of a number.",
      "points": 10,
      "score": 0,
      "sort_index": 0,
      "prog_lang": "python",
      "default_code": "def square(x):\n    pass",
      "solution_code": "def square(x):\n    return x * x",
      "code": "",
      "test_cases": [],
      "created_at": "2026-11-04T15:00:00Z",
      "updated_at": "2026-11-04T15:00:00Z",
      "submission_id": null,
      "submission_status": "",
      "console_output": ""
    }
  ]
}
```

Student-facing assignment responses may omit or blank instructor-only data at the repository layer.

### Test cases

A text test case uses:

```json
{
  "id": "44444444-4444-4444-8444-444444444444",
  "name": "Positive input",
  "question_id": "33333333-3333-4333-8333-333333333333",
  "type": "text",
  "timeoutSeconds": 5,
  "points": 10,
  "body": {
    "testcaseId": "44444444-4444-4444-8444-444444444444",
    "inputs": "4\n",
    "outputs": "16\n",
    "hidden": false
  }
}
```

A Bash test case's `body` contains `primaryBashFile` and `otherFiles`. Each file has `id`, `testcaseId`, `name`, `suffix`, `body`, and `primaryBash`.

### Classroom user

```json
{
  "first_name": "Ada",
  "last_name": "Lovelace",
  "email": "ada@example.edu",
  "state": "registered",
  "user_id": "55555555-5555-4555-8555-555555555555",
  "user_role": "student",
  "classroom_id": "11111111-1111-4111-8111-111111111111"
}
```

`state` is `uninvited`, `unregistered`, or `registered`.

## Authentication and account endpoints

### POST /api/auth/invite

Creates and emails an invitation. Access: global admin or instructor; only admins may grant the `admin` role.

Request:

```json
{"email":"ada@example.edu","user_role":"student","classroom_id":"11111111-1111-4111-8111-111111111111"}
```

```sh
curl -b cookies.txt -H "Content-Type: application/json" -d @invite.json \
  http://localhost:8080/api/auth/invite
```

Success: `201` with the created invitation (`id`, `email`, `role`, `token_hash`, `completed`, timestamps, `expires_at`, and `classroom_id`). Errors: `400` invalid email, `401` missing cookie, `422` invalid JSON, `500` authorization/email/database failure.

### POST /api/auth/register/:invitationId

Registers using the UUID path parameter and required `token` query parameter.

Request:

```json
{"first_name":"Ada","last_name":"Lovelace","password":"Example1!"}
```

```sh
curl -c cookies.txt -H "Content-Type: application/json" \
  -d '{"first_name":"Ada","last_name":"Lovelace","password":"Example1!"}' \
  "http://localhost:8080/api/auth/register/INVITATION_ID?token=INVITATION_TOKEN"
```

Passwords must be 8–64 characters and contain uppercase, lowercase, numeric, and special characters. Success: `200 {"message":"registration successful"}` plus all three auth cookies. Errors: `400` invalid ID/password, `422` invalid JSON, `500` invalid/expired/used invitation or database failure.

### POST /api/auth/login

Request: `{"email":"ada@example.edu","password":"Example1!"}`.

```sh
curl -c cookies.txt -H "Content-Type: application/json" \
  -d '{"email":"ada@example.edu","password":"Example1!"}' \
  http://localhost:8080/api/auth/login
```

Success: `200 {"message":"login successful"}` plus auth cookies. Errors: `400` invalid email, `422` invalid JSON, `500` invalid credentials or session failure.

### POST /api/auth/logout

Requires `session_id`; no body.

```sh
curl -b cookies.txt -c cookies.txt -X POST http://localhost:8080/api/auth/logout
```

Success: `200 {"message":"logout successful"}`; auth cookies are expired. Errors: `400` missing/invalid session cookie, `500` session deletion failure.

### POST /api/auth/password

For a logged-out reset, send `{"email":"ada@example.edu"}`. With an empty body, the endpoint uses the access cookie's subject.

```sh
curl -H "Content-Type: application/json" -d '{"email":"ada@example.edu"}' \
  http://localhost:8080/api/auth/password
```

Success is always `202 {"message":"if an account exists for that email, a reset link has been sent"}` to avoid account enumeration. An empty unauthenticated request returns `401`; email/SMTP/database failures return `500`.

### POST /api/auth/reset_password/:requestId

Requires the reset UUID and `token` query parameter. Request: `{"password":"NewExample1!"}`.

```sh
curl -c cookies.txt -H "Content-Type: application/json" \
  -d '{"password":"NewExample1!"}' \
  "http://localhost:8080/api/auth/reset_password/REQUEST_ID?token=RESET_TOKEN"
```

Success: `200 {"message":"password reset successful"}` plus new auth cookies. Errors: `400` invalid UUID/password, `422` invalid JSON, `500` invalid/expired/used reset request or database failure.

### GET /api/auth/reset_password/:requestId/valid

```sh
curl "http://localhost:8080/api/auth/reset_password/REQUEST_ID/valid?token=RESET_TOKEN"
```

Success: `200 {"message":"true"}` or `{"message":"false"}`. An invalid UUID returns `400`.

### POST /api/auth/refresh

Requires `refresh_token`; no body.

```sh
curl -b cookies.txt -c cookies.txt -X POST http://localhost:8080/api/auth/refresh
```

Success rotates both tokens and returns:

```json
{"message":"token refreshed","access_expires_at":1793811600000,"refresh_expires_at":1794416400000}
```

Errors: `401` missing, invalid, expired, or over-age session/refresh token.

### PUT /api/auth/:room_id/user

Adds existing users to a classroom and invites unknown users. Access: global admin or instructor.

Request:

```json
{"users":[{"email":"ada@example.edu","role":"student"}]}
```

```sh
curl -b cookies.txt -X PUT -H "Content-Type: application/json" -d @users.json \
  http://localhost:8080/api/auth/ROOM_ID/user
```

Success: `200 {"message":"users successfully added to classroom"}`. Errors: `400` invalid room/body, invalid role/action, or invitation failure; `401` missing cookie.

### PUT /api/auth/user_info

Updates profile fields. Omit/empty `email` to update the authenticated user; an admin may supply another user's email.

Request: `{"email":"","first_name":"Ada","last_name":"Byron"}`.

```sh
curl -b cookies.txt -X PUT -H "Content-Type: application/json" \
  -d '{"email":"","first_name":"Ada","last_name":"Byron"}' \
  http://localhost:8080/api/auth/user_info
```

Success: `202 {"message":"successfully changed user info"}`. Errors: `400` rejected update, `401` missing cookie, `422` invalid body.

### GET /api/auth/valid_login

```sh
curl -b cookies.txt http://localhost:8080/api/auth/valid_login
```

Always returns `200`: `{"message":"true"}` for a valid access token, otherwise `{"message":"false"}`.

### GET /api/auth/invite/:invite_id/valid

```sh
curl "http://localhost:8080/api/auth/invite/INVITATION_ID/valid?token=INVITATION_TOKEN"
```

Returns `200 {"message":"true"}` only for an existing, unexpired, unused invitation/token pair; otherwise `{"message":"false"}`. Invalid UUID: `400`.

### GET /api/auth/user_name

```sh
curl -b cookies.txt http://localhost:8080/api/auth/user_name
```

Success:

```json
{"FirstName":"Ada","LastName":"Lovelace","Email":"ada@example.edu","PasswordUpdatedAt":"2026-11-04T15:00:00Z"}
```

Errors: `401` missing cookie; `400` invalid token/user lookup failure. Note that these response keys intentionally use their current capitalized spelling.

### GET /api/auth/role

```sh
curl -b cookies.txt http://localhost:8080/api/auth/role
```

Success: `200 "student"` (a JSON string). Invalid/missing authentication may be returned by Echo directly; role lookup failure returns `500`.

## Classroom, assignment, and grade endpoints

### GET /api/classroom/all

Lists classrooms for the authenticated user.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/all
```

Success: `200 {"classrooms":[CLASSROOM,...]}`. Errors: `401` missing/invalid access token.

### POST /api/classroom

Access: global admin or instructor. Body is a [Classroom](#classroom) create shape; `name` is required.

```sh
curl -b cookies.txt -H "Content-Type: application/json" \
  -d '{"name":"CS 101","start_date":"2026-08-24","end_date":"2026-12-11","course_code":"CS-101","course_description":"Introduction to programming","banner_image_index":1}' \
  http://localhost:8080/api/classroom
```

Success: `201` with the created Classroom. Errors: `400` missing name, `401` missing cookie, `422` invalid body, `500` authorization/database failure.

### GET /api/classroom/:room_id

Access: member or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID
```

Success: `200` with a Classroom. Errors: `400` invalid UUID, `401` missing token, non-member, or lookup failure.

### PATCH /api/classroom/edit/:room_id

Access: admin or a global instructor who is an instructor in this classroom. Body uses the Classroom editable fields and requires `name`.

```sh
curl -b cookies.txt -X PATCH -H "Content-Type: application/json" \
  -d '{"name":"CS 101 A","start_date":"2026-08-24","end_date":"2026-12-11","course_code":"CS-101","course_description":"Section A","banner_image_index":2}' \
  http://localhost:8080/api/classroom/edit/ROOM_ID
```

Success: `202 {"message":"successfully edited classroom"}`. Errors: `400` missing name or rejected change; some invalid-body/UUID paths currently return `401`.

### DELETE /api/classroom/delete/:room_id

Access: admin or a global instructor who is an instructor in this classroom.

```sh
curl -b cookies.txt -X DELETE http://localhost:8080/api/classroom/delete/ROOM_ID
```

Success: `202 {"message":"successfully deleted classroom"}`. Errors: `400` rejected deletion; `401` missing token or invalid UUID.

### GET /api/classroom/:room_id/view_assignments

Returns student-visible assignments, including the caller's submission fields. Access: classroom member or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/view_assignments
```

Success: `200 {"assignments":[ASSIGNMENT,...]}`. Errors: `400` invalid UUID/non-member/query failure, `401` missing token.

### GET /api/classroom/:room_id/verbose_assignments

Returns full assignment/question/test-case data. Access: classroom staff or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/verbose_assignments
```

Success: `200 {"assignments":[ASSIGNMENT,...]}`. Errors: `400` invalid UUID/permission/query failure, `401` missing token.

### POST /api/classroom/:room_id/verbose_assignments

Upserts full assignment trees. Access is checked from each assignment's `classroom_id`, not only the path parameter; classroom staff or admin.

Request: `{"assignments":[ASSIGNMENT,...]}`.

```sh
curl -b cookies.txt -H "Content-Type: application/json" -d @assignments.json \
  http://localhost:8080/api/classroom/ROOM_ID/verbose_assignments
```

Success: `200 {"message":"successfully edited assignments"}`. Errors: `400` missing token, invalid body, authorization, or persistence failure.

### GET /api/classroom/:room_id/students

Access: classroom staff or admin. The caller is excluded from the returned list.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/students
```

Success: `202 [CLASSROOM_USER,...]`. Errors: `400` missing token, invalid room, authorization, or query failure.

### POST /api/classroom/:room_id/students

Adds existing users and invites unknown emails. Access: classroom staff or admin.

Request:

```json
{"students":[{"email":"ada@example.edu","user_role":"student"}]}
```

```sh
curl -b cookies.txt -H "Content-Type: application/json" -d @students.json \
  http://localhost:8080/api/classroom/ROOM_ID/students
```

Success: `202 [CLASSROOM_USER,...]` describing processed users. Errors: `400` missing token, invalid body/room, permission, email, or persistence failure.

### DELETE /api/classroom/:room_id/student

Access: classroom staff or admin. Body is a Classroom User; the identifying fields are passed to the datastore.

```sh
curl -b cookies.txt -X DELETE -H "Content-Type: application/json" \
  -d '{"email":"ada@example.edu","user_id":"55555555-5555-4555-8555-555555555555","user_role":"student","classroom_id":"11111111-1111-4111-8111-111111111111"}' \
  http://localhost:8080/api/classroom/ROOM_ID/student
```

Success: `202 {"message":"successfully removed student from classroom"}`. Errors: `400` missing token, invalid body/room, permission, or deletion failure.

### DELETE /api/classroom/assignment/:assignment_id

Access: classroom instructor or admin.

```sh
curl -b cookies.txt -X DELETE http://localhost:8080/api/classroom/assignment/ASSIGNMENT_ID
```

Success: `200 {"message":"successfully deleted assignment"}`; invalid ID, missing token, permission, or deletion failure returns `400`.

### DELETE /api/classroom/question/:question_id

Access: classroom instructor or admin.

```sh
curl -b cookies.txt -X DELETE http://localhost:8080/api/classroom/question/QUESTION_ID
```

Success: `200 {"message":"successfully deleted question"}`; invalid ID, missing token, permission, or deletion failure returns `400`.

### DELETE /api/classroom/testcase/:testcase_id

Access: classroom instructor or admin.

```sh
curl -b cookies.txt -X DELETE http://localhost:8080/api/classroom/testcase/TESTCASE_ID
```

Success: `200 {"message":"successfully deleted testcase"}`; invalid ID, missing token, permission, or deletion failure returns `400`.

### GET /api/classroom/assignment/:assignment_id

Access: member or admin. Students may retrieve only an assignment in `view` mode.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/assignment/ASSIGNMENT_ID
```

Success: `200` with an Assignment. Errors: `400` invalid ID, permission, or query failure; `401` missing token.

### POST /api/classroom/question/:question_id/submission

Saves code without starting the grader. Ordinary users update their own submission. A globally privileged admin/instructor/assistant can supply `user_id` to target another user.

Request:

```json
{"user_id":"55555555-5555-4555-8555-555555555555","code":"print(4 * 4)"}
```

`user_id` is normally omitted for a student's own save; server-controlled fields such as `id`, `question_id`, and `updated_at` need not be sent.

```sh
curl -b cookies.txt -H "Content-Type: application/json" \
  -d '{"code":"print(4 * 4)"}' \
  http://localhost:8080/api/classroom/question/QUESTION_ID/submission
```

Success: `202 {"message":"student code accepted"}`. Errors: `400` invalid body/question or save failure, `401` missing token.

### POST /api/classroom/verbose_questions

Upserts questions and their nested test cases. Access: classroom staff or admin, checked by each question's assignment.

Request: `{"questions":[QUESTION,...]}`.

```sh
curl -b cookies.txt -H "Content-Type: application/json" -d @questions.json \
  http://localhost:8080/api/classroom/verbose_questions
```

Success: `200 {"message":"successfully edited classrooms"}` (current response wording). Missing token, invalid body, permission, or persistence failures return `400`.

### GET /api/classroom/role/:room_id

Returns the admin role for a global admin; otherwise returns the caller's classroom role.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/role/ROOM_ID
```

Success: `200 "instructor"` (JSON string). Role lookup failure returns `500`; malformed authentication/UUID may be returned directly by Echo.

### GET /api/classroom/:room_id/grades

Access: classroom staff or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/grades
```

Success:

```json
{"grades":[{"student_id":"55555555-5555-4555-8555-555555555555","student_name":"Ada Lovelace","average_grade":92.5}]}
```

Errors: `400` invalid room/permission/query failure, `401` missing token.

### GET /api/classroom/:room_id/question/:question_id/grades

Access: classroom staff or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/question/QUESTION_ID/grades
```

Success:

```json
{"question_id":"33333333-3333-4333-8333-333333333333","question_name":"Square","max_points":10,"grades":[{"student_id":"55555555-5555-4555-8555-555555555555","student_name":"Ada Lovelace","score":10,"submission_id":"66666666-6666-4666-8666-666666666666"}]}
```

Errors: `400` invalid IDs/permission/query failure, `401` missing token.

### GET /api/classroom/:room_id/submission/:submission_id

Access: classroom staff or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/classroom/ROOM_ID/submission/SUBMISSION_ID
```

Success:

```json
{"submission_id":"66666666-6666-4666-8666-666666666666","code":"print(16)","console_output":"Passed 1/1 test cases.","automatic_score":10,"is_manual_grade":false,"manual_grade":0,"status":"passed"}
```

Errors: `400` invalid IDs/permission/query failure, `401` missing token.

### GET /api/classroom/:room_id/assignment/:assignment_id/student/:student_id

Access: classroom staff or admin.

```sh
curl -b cookies.txt \
  http://localhost:8080/api/classroom/ROOM_ID/assignment/ASSIGNMENT_ID/student/STUDENT_ID
```

Success:

```json
{"student_id":"55555555-5555-4555-8555-555555555555","assignment_id":"22222222-2222-4222-8222-222222222222","assignment_name":"Functions","grades":[{"question_id":"33333333-3333-4333-8333-333333333333","question_name":"Square","max_points":10,"score":10,"submission_id":"66666666-6666-4666-8666-666666666666"}]}
```

Errors: `400` invalid IDs/permission/query failure, `401` missing token.

### PATCH /api/classroom/:room_id/grades

Applies one or more manual-grade updates. Access: classroom staff or admin.

Request:

```json
{"updates":[{"question_id":"33333333-3333-4333-8333-333333333333","student_id":"55555555-5555-4555-8555-555555555555","manual_grade":true,"new_score":9}]}
```

```sh
curl -b cookies.txt -X PATCH -H "Content-Type: application/json" -d @grades.json \
  http://localhost:8080/api/classroom/ROOM_ID/grades
```

Success: `200 {"message":"grades updated successfully"}`. Errors: `400` invalid room/body/permission/update, `401` missing token.

## Grader endpoints

Grader start endpoints return immediately and run Docker asynchronously. Poll the corresponding status endpoint. A Docker launch failure changes a submission or solution run from `running` to `failed`.

### POST /api/grader/question/:question_id

Starts grading. With no `user_id`, it grades the authenticated user's submission. An optional `code` saves code first. Only global admins/instructors may target another user; a non-admin instructor must belong to the question's classroom.

Request for self:

```json
{"code":"print(16)"}
```

Request for another student:

```json
{"user_id":"55555555-5555-4555-8555-555555555555","code":"print(16)"}
```

```sh
curl -b cookies.txt -H "Content-Type: application/json" \
  -d '{"code":"print(16)"}' \
  http://localhost:8080/api/grader/question/QUESTION_ID
```

Success: `200 {"submission_id":"66666666-6666-4666-8666-666666666666"}`. Errors: `400` invalid question, permissions, or missing submission; `401` missing token.

### GET /api/grader/question/:question_id/submissions/history

Requires the `student_id` query parameter. Access: classroom staff or admin for the question's classroom.

```sh
curl -b cookies.txt \
  "http://localhost:8080/api/grader/question/QUESTION_ID/submissions/history?student_id=STUDENT_ID"
```

Success:

```json
[{"id":"77777777-7777-4777-8777-777777777777","submitted_at":"2026-11-04T15:00:00Z","score":10,"status":"passed","is_late":false}]
```

Errors: `400` invalid IDs/permission/query failure, `401` missing token.

### POST /api/grader/submissions/status

Polls one or more submissions.

Request:

```json
{"submission_ids":["66666666-6666-4666-8666-666666666666"]}
```

```sh
curl -b cookies.txt -H "Content-Type: application/json" \
  -d '{"submission_ids":["66666666-6666-4666-8666-666666666666"]}' \
  http://localhost:8080/api/grader/submissions/status
```

Success:

```json
[{"submission_id":"66666666-6666-4666-8666-666666666666","status":"passed","score":10,"console_output":"Passed 1/1 test cases."}]
```

Ordinary users receive only statuses they own; globally privileged admin/instructor/assistant users may retrieve the supplied IDs. Errors: `400` empty/invalid body or authorization/query failure, `401` missing token.

### POST /api/grader/question/:question_id/solution/run

Saves instructor solution code, creates a run, and starts it. Omit or set `testcase_id` to `null` to run all cases. Access: classroom staff or admin.

Request:

```json
{"testcase_id":null,"solution_code":"print(16)"}
```

```sh
curl -b cookies.txt -H "Content-Type: application/json" \
  -d '{"testcase_id":null,"solution_code":"print(16)"}' \
  http://localhost:8080/api/grader/question/QUESTION_ID/solution/run
```

Success: `200 {"run_id":"88888888-8888-4888-8888-888888888888"}`. Errors: `400` invalid question, permission, or persistence failure; `401` missing token.

### GET /api/grader/solution/run/:run_id

Polls an instructor solution run. Access is checked against the run's question; classroom staff or admin.

```sh
curl -b cookies.txt http://localhost:8080/api/grader/solution/run/RUN_ID
```

While running:

```json
{"status":"running","results":[]}
```

Completed example:

```json
{
  "status":"passed",
  "results":[
    {
      "testcase_id":"44444444-4444-4444-8444-444444444444",
      "name":"Positive input",
      "maxPoints":10,
      "points":10,
      "consoleOutput":"16\n",
      "output":"16\n"
    }
  ]
}
```

Errors: `400` invalid run, missing run, permission, or query failure; `401` missing token.

## Keeping this reference current

When routes change:

1. Update `HttpRouter.SetupRoutes` in `handler/router.go`.
2. Update the endpoint index and detailed section here in the same pull request.
3. Verify request fields against handler-local structs and `models/`.
4. Verify authorization in `service/`, not only in the handler.
5. Verify response status and shape at the handler's `c.JSON` call.

This reference documents current behavior, including a few legacy status-code and response-key inconsistencies. Fixing those contracts should be a separate, reviewed API change rather than a documentation-only edit.
