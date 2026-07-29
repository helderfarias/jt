# jt - JWT Terminal Inspector

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)

**jt** is a fast and lightweight terminal JWT inspector inspired by [jwt.io].

Inspect JSON Web Tokens directly from your terminal with syntax highlighting, formatted JSON output and an interactive terminal interface.

---

## Features

- Decode JWT tokens
- Display JWT header, payload and signature
- Syntax highlighting
- JSON formatting
- Automatic timestamp visualization
- Read tokens from:
  - command-line argument
  - stdin pipe
- Interactive terminal UI
- Cross-platform binary
  - macOS
  - Linux
  - Windows

---

## Screenshot

> Add your terminal screenshot here

```text
+--------------------------------+
| JWT Header                     |
|                                |
| {                              |
|   "alg": "HS256",              |
|   "typ": "JWT"                 |
| }                              |
|                                |
+--------------------------------+