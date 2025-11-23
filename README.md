# Forum Project

## Description

This project is a web-based forum application developed in Go, utilizing SQLite as the embedded database. It enables user communication through posts and comments, supports post categorization, liking/disliking of posts and comments, and provides filtering options for posts. The application handles user authentication (registration, login, logout) and ensures data persistence with migrations. It is containerized using Docker for easy deployment and portability.

The forum adheres to the project requirements:
- **Authentication**: Users register with email, username, and password (hashed with bcrypt). Sessions are managed via cookies with UUID tokens and expiration.
- **Communication**: Registered users create posts with categories and add comments. All users (registered or not) can view content.
- **Likes/Dislikes**: Registered users can like or dislike posts/comments; counts are visible to all.
- **Filtering**: Posts can be filtered by categories, user-created posts, or liked posts (for logged-in users).
- **Database**: Uses SQLite with queries for SELECT, CREATE, INSERT, and more. Includes an entity-relationship structure via tables like users, posts, comments, likes, categories, sessions.
- **Error Handling**: Manages HTTP status codes, technical errors, and validation.
- **Docker**: The application is fully Dockerized.

No frontend frameworks are used—pure HTML, CSS, and JavaScript for the UI.

## Features

- User registration and login with password hashing (bcrypt).
- Session management using cookies and UUID tokens.
- Post creation with title, content, and multiple categories.
- Commenting on posts.
- Liking and disliking posts and comments (with toggle and removal logic).
- Viewing individual posts with comments, likes, and user status.
- Profile page showing user's posts, comments, or liked content.
- Filtering posts by categories on the home page.
- Error pages for invalid requests (e.g., 404, 405, 500).
- Database migrations to initialize schema and seed data (users, posts, categories).
- Static file serving for CSS, JS, and favicon.
- Logging for requests, errors, and actions.

## Requirements

- Go 1.24 or higher.
- Docker (for containerized deployment).
- SQLite (embedded, no separate installation needed).
- Allowed packages: Standard Go libraries, `github.com/mattn/go-sqlite3`, `golang.org/x/crypto/bcrypt`, `github.com/google/uuid`.

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/Omniscient552/forum.git
   cd forum
   ```

## Launch 

1. Run the server:
   ```bash
   go run cmd/forum/main.go
   ```

2. Access the forum in your browser at `http://localhost:8080`.

   - The database (`forum.db`) will be created automatically, and migrations will run to set up tables and seed initial data (e.g., categories, sample users/posts).

## Using Docker

The project includes a `Dockerfile` for multi-stage building (builder stage with Go, runtime stage with Alpine). A `run.sh` script is provided to automate the build and run process.

1. Build and run using the `run.sh` script:
   ```bash
   chmod +x run.sh
   ./run.sh
   ```
   - The script:
     - Removes `.DS_Store` files.
     - Builds the Docker image (`forum-image`).
     - Stops and removes any existing container named `forum-container`.
     - Runs a new container in detached mode, mapping port `8080:8080`.
     - Displays container logs.

2. Alternatively, run manually:
   ```bash
   docker build -t forum-image .
   docker run -p 8080:8080 --detach --name forum-container forum-image
   ```

3. Access at `http://localhost:8080`.

   - The image includes the compiled binary, static files, templates, migrations, and an initial database.
   - Exposed port: 8080.
   - Maintainer: Omniscient552.

4. View logs (if needed):
   ```bash
   docker logs forum-container
   ```

## Project Structure

```
├── cmd/                            # Entry point for the application
│   └── forum
│       └── main.go                 # Main executable file
├── internal/
│   ├── app/                        # Application startup logic
│   │   └── app.go
│   ├── database/
│   │   └── database.go             # SQLite connection and migration logic
│   ├── models/
│   │   └── models.go               # Data models (User, Post, Comment, etc.)
│   ├── server/
│   │   ├── handlers/               # HTTP handlers for routes
│   │   │   ├── home_page.go        # Home page with post filtering
│   │   │   ├── like_handler.go     # Like/dislike handling
│   │   │   ├── login_page.go       # Login page and session creation
│   │   │   ├── logout_page.go      # Logout page and session deletion
│   │   │   ├── new_post_page.go    # New post creation page
│   │   │   ├── post_page.go        # Individual post view with comments
│   │   │   ├── profile_page.go     # User profile with filters (posts, comments, likes)
│   │   │   ├── registration_page.go# Registration page with validation
│   │   │   ├── render_error_page.go# Error page rendering
│   │   │   └── utils.go            # Utility functions (templates, session checks, etc.)
│   │   ├── middleware/
│   │   │  └── auth.go              # Authentication middleware
│   │   ├── routes/
│   │   │   └── routes.go           # Route setup and multiplexing
│   │   └── server.go               # Server startup
├── migrations/
│   └── 001_init.sql                # SQL migration script for schema and seed data
├── web/
│   ├── static/                     # Static assets
│   │   ├── css/
│   │   │   └── styles.css          # CSS styles
│   │   ├── favicon/
│   │   │   └── Icon.ico            # Favicon
│   │   └── js/
│   │       └── script.js           # JavaScript scripts
│   └── templates/                  # HTML templates
│        ├── home.html              # Home page template
│        ├── login.html             # Login template
│        ├── registration.html      # Registration template
│        ├── post.html              # Post view template
│        ├── profile.html           # Profile template
│        ├── new_post.html          # New post template
│        └── error.html             # Error template
├── .dockerignore                   # Docker ignore file
├── Dockerfile                      # Docker configuration
├── go.mod                          # Go module dependencies
├── go.sum                          # Go module checksums
├── forum.db                        # SQLite database file
├── run.sh                          # Script to build and run Docker
└── README.md                       # Project documentation
```

## Technologies Used

- **Backend**: Go (standard libraries for HTTP, SQL, etc.).
- **Database**: SQLite (with `github.com/mattn/go-sqlite3` driver).
- **Security**: Bcrypt for password hashing (`golang.org/x/crypto/bcrypt`), UUID for session tokens (`github.com/google/uuid`).
- **Templating**: Go's `html/template` for rendering HTML.
- **Containerization**: Docker (multi-stage build with Alpine base).
- **Frontend**: Plain HTML, CSS, and JavaScript (no frameworks).

## Good Practices and Notes

- **Error Handling**: Custom error pages, logging with `log`, and HTTP status codes.
- **Validation**: Input trimming, length checks, regex for usernames/emails/passwords, uniqueness checks.
- **Security**: Passwords are hashed; sessions expire after 24 hours; middleware protects routes.
- **Migrations**: Runs only if not applied, tracks via `migrations` table.

## License

This project is licensed under the MIT License. See the LICENSE file for details.

## Author

- Maintainer: Omniscient552.
