---
title: Special Commands
description: Backslash commands and built-in commands available inside the pgxcli REPL.
keywords: [psql backslash commands, list tables postgres, describe table postgres, psql commands, session commands]
sidebar_position: 5
---

pgxcli supports PostgreSQL-style backslash commands. Type them directly at the prompt. Enter `\?` to list available commands and aliases, or press Tab after typing a backslash command prefix.

---

## Session Commands

These control your session:

| Command | Description |
|---------|-------------|
| `\q`, `\quit`, `\exit` | Quit pgxcli (case-insensitive) |
| `\c <database>` | Switch to a different database on the same server |
| `\connect <database>` | Same as `\c` |
| `\conninfo` | Show current connection details (database, user, host, port) |

### Switching Databases

```
\c other_db
```

pgxcli closes the current connection and opens a new one to `other_db`. The server, user, and port stay the same.

### Connection Info

```
\conninfo
```

Outputs something like:

```
You are connected to database "mydb" as user "postgres" on Host "localhost" at port 5432
```

---

## Catalog Commands

Press Tab to discover catalog commands, or enter `\?` to see their usage.

| Command | Description |
|---------|-------------|
| `\d [pattern]` | Describe a table, view, or other object |
| `\dt [pattern]` | List tables |
| `\dv [pattern]` | List views |
| `\di [pattern]` | List indexes |
| `\ds [pattern]` | List sequences |
| `\df [pattern]` | List functions |
| `\l` | List all databases |
| `\dn` | List schemas |
| `\du` | List roles |
| `\dx [pattern]` | List installed extensions |
| `\dx+ [extension]` | List the objects in each installed extension, or specify an exact extension name |

:::tip
Commands with `[pattern]` accept an optional filter. For example, `\dt public.*` lists only tables in the `public` schema.
:::

---

## Query Buffer

Enter SQL without a final semicolon to keep editing. On the next line, enter a buffer command or continue typing SQL.

| Command | Description |
|---------|-------------|
| `\g` | Execute the pending query, or repeat the previous statement if the buffer is empty |
| `\p`, `\print` | Show the pending query and return it to the editor. Show the previous statement if the buffer is empty |
| `\r`, `\reset` | Clear the pending query |
| `\watch [seconds] [count=N]` | Repeat one pending or previous statement. The default interval is 2 seconds. Use Ctrl+C to stop |

Backslashes inside SQL strings, identifiers, dollar-quoted bodies, and comments are treated as SQL text. Submit one backslash command at a time. Watch output prints directly to the terminal so you can see each result as it arrives.

## Change the Working Directory

Use `\cd` to change the working directory used for local paths:

```text
\cd migrations
\cd ../sql
\cd "directory with spaces"
```

Running `\cd` without a directory changes to your home directory. Paths may be absolute, relative to the current working directory, or start with `~` to refer to your home directory.

Press `Tab` after `\cd` to complete directory names. Hidden directories are suggested when the name being completed starts with `.`.

---

## Built-in Commands

These are pgxcli-specific:

| Command | Description |
|---------|-------------|
| `\\clear` | Clear the terminal screen |

---

## SQL Execution

Anything that isn't a special command is treated as SQL and sent to the database.
