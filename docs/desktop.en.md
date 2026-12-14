# Desktop build and usage

The desktop edition opens the existing frontend in a native webview and runs the
Go backend in the same process, with a local SQLite database. It is separate
from the existing PostgreSQL server, web deployment, and CLI. It starts with an
empty local portfolio and does not migrate an existing PostgreSQL database.

## Requirements

- Go 1.25.5 or later, Node.js and npm compatible with `frontend/package-lock.json`.
- Network access to download build dependencies. Live market data also requires
  network access when using the application.
- Linux build: a C compiler, `pkg-config`, GTK 3 and WebKitGTK **4.1** development
  packages. At runtime the matching GTK 3 and WebKitGTK 4.1 libraries and their
  helper processes must be installed. The binary is dynamically linked and is
  not an AppImage; build on a compatible Linux distribution and architecture.
- Windows runtime: Microsoft Edge WebView2 Runtime. The Windows build targets
  amd64 and uses the installed system runtime; it does not bundle WebView2.

## Build

All desktop build scripts are in `scripts/desktop/` and run from any directory.
They install frontend dependencies with `npm ci` (replacing `frontend/node_modules`),
build the static desktop frontend, and embed it in the executable. They do not
touch existing PostgreSQL or SQLite data.

On Linux:

```sh
./scripts/desktop/build-linux.sh
```

Output: `dist/desktop/linux/stocks-calculator`.

On Windows PowerShell:

```powershell
.\scripts\desktop\build-windows.ps1
```

Output: `dist/desktop/windows/stocks-calculator.exe`. A console window is
currently used for startup error messages. From Linux or another Unix-like
system, `./scripts/desktop/build-windows.sh` cross-builds the same Windows
amd64 executable. Cross-compilation does not substitute for testing on Windows.

Run the executable directly; Docker, PostgreSQL, a separate Go server, and Node.js
are not needed at runtime. Closing the application stops its local server. On
Linux, run it from a terminal to see startup errors. The local server only binds
to loopback and uses a new private capability each launch. This is not protection
against malware running under the same OS account.

## Data and backups

- Linux: `$XDG_DATA_HOME/stocks-calculator/portfolio.sqlite3`, or
  `~/.local/share/stocks-calculator/portfolio.sqlite3` if `XDG_DATA_HOME` is unset.
- Windows: `%LOCALAPPDATA%\stocks-calculator\portfolio.sqlite3` (falling back to
  the user's configuration directory if `LOCALAPPDATA` is unavailable).

The profile tab can save a JSON backup through a native save dialog and restore
one through the file picker. Restore **replaces all local profiles and their
portfolio data**, after confirmation. Backups contain sensitive financial data
and are not encrypted; store them securely. Keep backups before updating the app
and verify they can be restored. Removing or replacing the executable does not
intentionally remove the database; deleting the data directory does.

The webview and platform file dialogs depend on the installed operating system.
The application has not been packaged as a platform installer; copying the
executable alone does not install its system webview dependencies.

## Desktop smoke test

On each supported OS, start the built executable and create a profile. Close
and reopen the app to check persistence. Export a backup, rename the profile,
then restore the file and confirm the original profile name returns. Cancel an
additional restore and check it does not change the portfolio. Close the window
and check that the application process exits. Use disposable test data for this
check: restoring a backup replaces the current local portfolio.
