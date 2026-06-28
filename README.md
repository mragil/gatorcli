# Gator CLI

Gator CLI is a command-line RSS feed aggregator written in Go. It lets you register users, follow RSS feeds, and browse the latest posts stored in a PostgreSQL database.

## Requirements

Before running Gator CLI, make sure you have the following installed on your machine:

- **Go** (version 1.24 or later): [https://go.dev/doc/install](https://go.dev/doc/install)
- **PostgreSQL** (version 14 or later is recommended): [https://www.postgresql.org/download/](https://www.postgresql.org/download/)

You will also need a running PostgreSQL database that Gator CLI can connect to.

## Installation

The easiest way to install Gator CLI is with `go install`.

From the project root, run:

```bash
go install
```

This will build and install the `gatorcli` binary into your `$GOPATH/bin` directory. Make sure that directory is included in your system's `PATH` so you can run the command from anywhere.

Alternatively, if the module is hosted in a Go module repository, you can install it directly with:

```bash
go install github.com/yourusername/gatorcli@latest
```

> Replace `github.com/yourusername/gatorcli` with the actual import path of the module.

## Database Setup

Create a PostgreSQL database for the application. For example:

```bash
createdb gator
```

Then apply the schema files in `sql/schema/` in order to create the required tables (`users`, `feeds`, `feed_follow`, `posts`). You can use any migration tool, or run the SQL files manually:

```bash
psql -d gator -f sql/schema/001_users.sql
psql -d gator -f sql/schema/002_feeds.sql
psql -d gator -f sql/schema/003_feed_follow.sql
psql -d gator -f sql/schema/004_feeds_last_fetched_at.sql
psql -d gator -f sql/schema/005_posts.sql
```

## Configuration

Gator CLI reads its configuration from a JSON file named `.gatorconfig.json` in your home directory.

Create the file at:

- Linux/macOS: `~/.gatorconfig.json`
- Windows: `%USERPROFILE%\.gatorconfig.json`

Use the following format:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url`: a PostgreSQL connection string for the database you created.
- `current_user_name`: the name of the currently logged-in user. The CLI updates this field automatically when you register or log in, so you can leave it empty at first.

## Running the Program

Once the binary is installed and the config file is in place, run commands with:

```bash
gatorcli <command> [arguments]
```

## Example Commands

Here are a few of the commands you can run:

### Register a new user

```bash
gatorcli register alice
```

This creates a new user and sets them as the current user.

### Log in as an existing user

```bash
gatorcli login alice
```

### List all users

```bash
gatorcli users
```

### Add an RSS feed

```bash
gatorcli addfeed "Boot.dev Blog" https://www.boot.dev/blog
```

You must be logged in to add a feed. The feed is automatically followed by the current user.

### Follow an existing feed

```bash
gatorcli follow https://www.boot.dev/blog
```

### List feeds you are following

```bash
gatorcli following
```

### Aggregate feed posts

```bash
gatorcli agg 10m
```

This starts a loop that fetches posts from feeds every 10 minutes. Use any valid Go duration string, such as `30s`, `5m`, or `1h`.

### Browse recent posts

```bash
gatorcli browse 5
```

Displays the 5 most recent posts. If no number is provided, it defaults to 2.

### Unfollow a feed

```bash
gatorcli unfollow https://www.boot.dev/blog
```

### Reset all user data

```bash
gatorcli reset
```

> Use this command with care, as it removes all user records from the database.
