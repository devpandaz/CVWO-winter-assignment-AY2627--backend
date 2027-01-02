# CVWO Winter Assignment AY26/27: Gossip with Go (GwG)

Name: Yeo Xian Hui

NUS SOC CS Y1S1 (as of when attempting this assignment)

**This is the backend of the web forum written in Go.**

Click for the [frontend repo](https://github.com/devpandaz/CVWO-winter-assignment-AY2627--frontend).

## Getting Started

### Installing Go

Download and install Go by following the instructions [here](https://go.dev/doc/install).

### Creating a PostgreSQL database

This app requires a PostgreSQL database, and an extension called [ltree](https://www.postgresql.org/docs/current/ltree.html) to store hierarchical tree-like data type, in this case post comments.

1. Create an empty database and stand by with its [connection string](https://www.geeksforgeeks.org/postgresql/postgresql-connection-string/).

   E.g.: `postgres://YourUserName:YourPassword@YourHostname:5432/YourDatabaseName`

2. Using tools like [psql](https://www.postgresql.org/docs/current/app-psql.html), connect to the database and run:
   ```
   CREATE EXTENSION ltree;
   ```

### Running the app

1. [Fork](https://docs.github.com/en/get-started/quickstart/fork-a-repo#forking-a-repository) this repo.
2. [Clone](https://docs.github.com/en/get-started/quickstart/fork-a-repo#cloning-your-forked-repository) **your** forked repo.
3. Open your terminal and navigate to the directory containing your cloned project.
4. Create a new file `.env` and populate the following environment variables:

   ```
   DSN=[connection string for the newly-created database]

   ACCESS_TOKEN_SECRET=[JWT sign key for access token]
   REFRESH_TOKEN_SECRET=[JWT sign key for refresh token]
   ```

   > To generate secret keys for the Access and Refresh JWTs, you can use Node.js: 
   >
   > ```js
   > const crypto = require("crypto");
   > const secret = crypto.randomBytes(64).toString("hex");
   > console.log(secret);
   > ```
   >
   > or Python:
   >
   > ```python
   > import secrets
   > secret = secrets.token_hex(32)
   > print(secret)
   > ```
   > 
   > Ensure you generate two different secret keys for the Access And Refresh JWTs respectively. 

   > `Access token` is the JWT issued by backend and stored in-memory (state) in frontend to make authenticated requests to the backend.
   >
   > `Refresh token` is the JWT issued by the backend and stored in user browser cookies to refresh the in-memory (state) access token.
   >
   > Idea from:
   >
   > - https://www.freecodecamp.org/news/how-to-build-a-secure-authentication-system-with-jwt-and-refresh-tokens/
   > - https://mannharleen.github.io/2020-04-10-handling-jwt-securely-part-2/

5. Run database migrations:
    ```bash
    go run ./cmd/database
    ```

6. Start the backend server at http://localhost:8000:
    ```bash
    go run ./cmd/server
    ```

7. [Setup](https://github.com/devpandaz/CVWO-winter-assignment-AY2627--frontend#installation) the frontend. 

8. Start using the website.

## Database Schema

> "Decide who may edit or delete topics, and state your choice in your README."

As can be seen below, I decided to be like Reddit and implement moderators with permissions.

A moderator with `Config` permission can edit a topic, and a **full** (`Everything`) moderator can delete a topic.

See [`permissions` table schema](#permissions).

### Entity Relation Diagram (ERD)

- [SVG](./ERD/erd.svg)
- [PNG](./ERD/erd.png)

### comment_votes

| Column     | Type                     | Nullable | Key    | References  |
| ---------- | ------------------------ | -------- | ------ | ----------- |
| user_id    | bigint                   | no       | PK, FK | users.id    |
| comment_id | bigint                   | no       | PK, FK | comments.id |
| upvote     | boolean                  | no       |        |             |
| created_at | timestamp with time zone | no       |        |             |
| updated_at | timestamp with time zone | no       |        |             |

### comments

| Column     | Type                     | Nullable | Key | References |
| ---------- | ------------------------ | -------- | --- | ---------- |
| id         | bigint                   | no       | PK  |            |
| created_at | timestamp with time zone | no       |     |            |
| updated_at | timestamp with time zone | no       |     |            |
| path       | ltree                    | no       |     |            |
| body       | text                     | no       |     |            |
| upvotes    | bigint                   | no       |     |            |
| user_id    | bigint                   | yes      | FK  | users.id   |
| post_id    | bigint                   | no       | FK  | posts.id   |

### permissions

| Column      | Type   | Nullable | Key | References |
| ----------- | ------ | -------- | --- | ---------- |
| id          | bigint | no       | PK  |            |
| name        | text   | no       |     |            |
| description | text   | no       |     |            |

#### Reference: List of permissions of topic moderators

| Name             | Description                                                                   |
| ---------------- | ----------------------------------------------------------------------------- |
| Everything       | Full access including the ability to manage moderator access and permissions. |
| Config           | Manage topic look and feel.                                                   |
| Posts & Comments | Take action on content.                                                       |

### post_votes

| Column     | Type                     | Nullable | Key    | References |
| ---------- | ------------------------ | -------- | ------ | ---------- |
| user_id    | bigint                   | no       | PK, FK | users.id   |
| post_id    | bigint                   | no       | PK, FK | posts.id   |
| upvote     | boolean                  | no       |        |            |
| created_at | timestamp with time zone | no       |        |            |
| updated_at | timestamp with time zone | no       |        |            |

### posts

| Column     | Type                     | Nullable | Key | References  |
| ---------- | ------------------------ | -------- | --- | ----------- |
| id         | bigint                   | no       | PK  |             |
| created_at | timestamp with time zone | no       |     |             |
| updated_at | timestamp with time zone | no       |     |             |
| title      | text                     | no       |     |             |
| body       | text                     | no       |     |             |
| upvotes    | bigint                   | no       |     |             |
| topic_name | text                     | no       | FK  | topics.name |
| user_id    | bigint                   | yes      | FK  | users.id    |

### refresh_tokens

| Column      | Type                     | Nullable | Key    | References |
| ----------- | ------------------------ | -------- | ------ | ---------- |
| id          | bigint                   | no       | PK     |            |
| created_at  | timestamp with time zone | no       |        |            |
| updated_at  | timestamp with time zone | no       |        |            |
| user_id     | bigint                   | no       | FK     | users.id   |
| token_hash  | text                     | no       | unique |            |
| jti         | text                     | no       |        |            |
| expires_at  | timestamp with time zone | no       |        |            |
| revoked_at  | timestamp with time zone | yes      |        |            |
| replaced_by | text                     | yes      |        |            |
| ip          | text                     | no       |        |            |
| user_agent  | text                     | no       |        |            |

### topic_moderator\_\_permissions

| Column                     | Type   | Nullable | Key    | References                  |
| -------------------------- | ------ | -------- | ------ | --------------------------- |
| topic_moderator_topic_name | text   | no       | PK, FK | topic_moderators.topic_name |
| topic_moderator_user_id    | bigint | no       | PK, FK | topic_moderators.user_id    |
| permission_id              | bigint | no       | PK, FK | permissions.id              |

### topic_moderators

| Column     | Type                     | Nullable | Key    | References  |
| ---------- | ------------------------ | -------- | ------ | ----------- |
| topic_name | text                     | no       | PK, FK | topics.name |
| user_id    | bigint                   | no       | PK, FK | users.id    |
| created_at | timestamp with time zone | no       |        |             |
| updated_at | timestamp with time zone | no       |        |             |

### topics

| Column       | Type                     | Nullable | Key | References |
| ------------ | ------------------------ | -------- | --- | ---------- |
| name         | text                     | no       | PK  |            |
| display_name | text                     | no       |     |            |
| description  | text                     | no       |     |            |
| created_at   | timestamp with time zone | no       |     |            |
| updated_at   | timestamp with time zone | no       |     |            |

### users

| Column     | Type                     | Nullable | Key    | References |
| ---------- | ------------------------ | -------- | ------ | ---------- |
| id         | bigint                   | no       | PK     |            |
| created_at | timestamp with time zone | no       |        |            |
| updated_at | timestamp with time zone | no       |        |            |
| name       | text                     | no       |        |            |
| email      | text                     | no       | unique |            |
| password   | text                     | no       |        |            |

## Technologies

- [go-chi](https://github.com/go-chi/chi) as a web framework.
- [PostgreSQL](https://www.postgresql.org/) for RDBMS, and production database hosted on [Neon](https://neon.com/).
- [GORM](https://gorm.io/) as ORM library.

## Deployment

This Golang backend is hosted on [Render](https://render.com/).

## Use of AI

**No** AI was used throughout the whole assignment, except:
- Google AI Overview during general Google Searches
- To generate human-like mock Topic, Posts and Comments for data seeding