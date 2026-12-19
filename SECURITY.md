# Security Policy

## Reporting a Vulnerability

Please **do not** open a public issue for security vulnerabilities (especially anything involving `POESESSID`, Windows DPAPI storage, `go-selfupdate` / checksum verification, or URL/shell handling).

Instead, report privately via **[GitHub Security Advisories](https://github.com/GofMan5/poe2-luxury-helper/security/advisories/new)**.

## Security Guarantees

- Credentials (`POESESSID`, future OAuth tokens) are encrypted using **Windows DPAPI** (`CryptProtectData`) under the current user profile, zeroed in memory after use, and redacted in `log/slog`.
- Auto-updates verify **SHA-256 checksums** (`checksums.txt`) via `github.com/creativeprojects/go-selfupdate` before replacing the executable.
- `win32.OpenURL` strictly allows only `http://` and `https://` schemes.
- Optional `pprof` profiling is disabled by default and intended strictly for loopback (`127.0.0.1`) development use.
- Releases ship with SHA-256 `checksums.txt` for independent verification.
