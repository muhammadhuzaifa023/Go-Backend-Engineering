# Go Language – Commands & Developer Notes

**Project:** Wallet Service  
**Language:** Go  
**Environment:** Windows / PowerShell / VS Code  
**Go Version:** 1.27.5

---

# 1. GO VERSION & ENVIRONMENT COMMANDS

## 1.1 Check Go Version

```powershell
go version
```

**Purpose:**

Checks which Go version is installed on the system.

**Example Output:**

```text
go version go1.27.5 windows/amd64
```

**Explanation:**

- `go`: Go command-line tool.
- `version`: Displays the installed Go version.
- `windows/amd64`: Operating system and architecture.

**When to use:** When verifying Go installation or troubleshooting version-related issues.

## 1.2 Check GOROOT

```powershell
go env GOROOT
```

**Purpose:**

Displays the location where Go is installed.

**Example:**

```text
E:\SYMLINK\Go
```

**Explanation:**

`GOROOT` identifies the Go installation directory, including its standard library and compiler tools.

## 1.3 Check GOPATH

```powershell
go env GOPATH
```

**Purpose:**

Displays the Go workspace directory.

**Example:**

```text
C:\Users\Username\go
```

**Explanation:**

GOPATH is commonly used for storing downloaded Go modules' cache and installed Go tools.

## 1.4 Check Current Module File

```powershell
go env GOMOD
```

**Purpose:**

Displays the absolute path of the current project's `go.mod` file.

**Example:**

```text
E:\Huzaifa\Go Projects\wallet-service\go.mod
```

**When to use:** To verify that the terminal is operating inside the expected Go module.

---

# 2. GO MODULE COMMANDS

## 2.1 Initialize a Go Module

```powershell
go mod init wallet-service
```

**Purpose:**

Initializes a new Go module in the current project directory.

**Explanation:**

- `go`: Go command-line tool.
- `mod`: Module management command.
- `init`: Initializes a new module.
- `wallet-service`: Module path/name.

**Result:**

Creates a `go.mod` file.

**Example go.mod:**

```go
module wallet-service

go 1.27.5
```

**Important:** Run this when starting a new module. Do not run it again if the project already has a `go.mod` file.

## 2.2 Display Module Information

```powershell
go list -m
```

**Purpose:**

Displays the current module path.

**Example Output:**

```text
wallet-service
```

## 2.3 List Project Packages

```powershell
go list ./...
```

**Purpose:**

Lists all packages in the current module and its subdirectories.

**Explanation:**

- `go list`: Lists Go packages.
- `./...`: Includes the current directory and all nested directories.

**Example Output:**

```text
wallet-service
wallet-service/wallet
```

**When to use:** To verify package structure and discover packages in the project.

## 2.4 Download Module Dependencies

```powershell
go mod download
```

**Purpose:**

Downloads dependencies declared in the module.

## 2.5 Clean Up Module Dependencies

```powershell
go mod tidy
```

**Purpose:**

Adds missing dependencies and removes unused dependencies from module requirements.

**Important:** Run this when dependencies change or after importing external packages.

---

# 3. CODE FORMATTING COMMANDS

## 3.1 Format a Single Go File

```powershell
gofmt -w main.go
```

**Purpose:**

Formats the specified Go file and writes the formatted result back to the original file.

**Explanation:**

- `gofmt`: Go's built-in formatter.
- `-w`: Write the formatted result back to the source file.
- `main.go`: File to format.

## 3.2 Format Multiple Go Files

```powershell
gofmt -w main.go wallet.go
```

**Purpose:**

Formats multiple Go files in a single command.

## 3.3 Format a File Inside a Folder

```powershell
gofmt -w wallet/profile.go
```

**Purpose:**

Formats `profile.go` inside the `wallet` directory.

## 3.4 Format All Go Files in the Current Directory and Subdirectories

```powershell
gofmt -w .
```

**Purpose:**

Formats Go source files recursively under the specified directory.

**Important:** This modifies the source files. Review your changes before committing them.

---

# 4. RUNNING & BUILDING GO APPLICATIONS

## 4.1 Run a Single Go File

```powershell
go run main.go
```

**Purpose:**

Compiles and executes the specified Go file.

**Note:** This approach is useful for simple single-file examples. It does not automatically include other source files in the same package.

## 4.2 Run the Current Go Package

```powershell
go run .
```

**Purpose:**

Compiles and executes the Go package in the current directory.

**Why we use it in Wallet Service:**

Our `main.go` and `wallet.go` belong to the same package. Running `go run .` includes the package's Go source files.

## 4.3 Build the Application

```powershell
go build .
```

**Purpose:**

Compiles the current package and creates an executable when building a main package.

**Difference:**

- `go run .` compiles and executes.
- `go build .` compiles and produces a build artifact.

---

# 5. TESTING & CODE QUALITY COMMANDS

## 5.1 Run Tests

```powershell
go test ./...
```

**Purpose:**

Runs tests in all packages in the current module.

## 5.2 Run Tests with Detailed Output

```powershell
go test -v ./...
```

**Purpose:**

Displays detailed test execution information.

## 5.3 Run Static Analysis

```powershell
go vet ./...
```

**Purpose:**

Checks Go code for suspicious constructs and common programming mistakes.

## 5.4 Run Race Detector

```powershell
go test -race ./...
```

**Purpose:**

Detects certain data races in concurrent Go programs.

**When to use:** Especially when working with goroutines and shared data.

---

# 6. POWERSHELL FILE MANAGEMENT COMMANDS

These are PowerShell commands, not Go commands.

## 6.1 Copy a File

```powershell
Copy-Item .\main.go .\phase1-backup.txt
```

**Purpose:**

Creates a backup copy of `main.go`.

**Explanation:**

- `Copy-Item`: PowerShell command to copy files.
- `.\main.go`: Source file.
- `.\phase1-backup.txt`: Destination file.

## 6.2 Display Current Directory

```powershell
Get-Location
```

**Purpose:**

Displays the current working directory.

## 6.3 List Files and Folders

```powershell
Get-ChildItem
```

**Purpose:**

Displays files and folders in the current directory.

## 6.4 Change Directory

```powershell
cd "E:\Huzaifa\Go Projects\wallet-service"
```

**Purpose:**

Moves the terminal to the specified directory.

---

# 7. IMPORTANT SYMBOLS USED IN GO COMMANDS

| Symbol | Meaning |
|---|---|
| `.` | Current directory |
| `./...` | Current directory and nested directories |
| `-w` | Write formatted output back to files |
| `/` | Separates directory/package path components |
| `.\` | Current directory path in PowerShell |

---

# 8. OUR WALLET SERVICE DEVELOPMENT WORKFLOW

Whenever we make changes to our Go project, we can follow this workflow:

### Step 1 – Format Code

```powershell
gofmt -w .
```

### Step 2 – Check Packages

```powershell
go list ./...
```

### Step 3 – Run Static Analysis

```powershell
go vet ./...
```

### Step 4 – Run Tests

```powershell
go test ./...
```

### Step 5 – Run Application

```powershell
go run .
```

---

# 9. IMPORTANT REMINDERS

1. `go.mod` identifies the Go module.
2. `go run .` executes the current package.
3. `gofmt` formats Go source code.
4. `go list ./...` lists packages recursively.
5. `go test ./...` runs tests across packages.
6. `go vet ./...` checks suspicious code patterns.
7. PowerShell commands and Go commands are different.
8. Always check the current directory before executing project commands.

---

**Document Status:** Continuously Updated  
**Project:** Wallet Service – Go Learning Journey  
**Learning Phase:** Phase 2 – Advanced Go Programming