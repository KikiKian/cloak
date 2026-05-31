# Cloak — MAC Address Randomizer (Windows)

A simple Go-based CLI tool that generates and applies a randomized MAC address to your active network adapter on Windows to bypass router internet restrictions.

---

## 1. Install build tool (one-time)

Run:

```powershell
go install github.com/akavel/rsrc@latest
```

## 2. Generate Windows resource file

Inside your project folder:

```powershell
rsrc -manifest cloak.manifest -o rsrc.syso
```

This embeds the admin-request rule into the executable.

## 3. Build your executable

```powershell
go build -o cloak.exe
```

Now cloak.exe will automatically request admin rights when launched.

## 4. Install globally as cloak

Create a folder:

```powershell
New-Item -ItemType Directory -Force C:\Tools\cloak
```

Move the binary:

```powershell
Move-Item -Force .\cloak.exe C:\Tools\cloak\
```

## 5. Add to PATH

Run:

```powershell
$current = [Environment]::GetEnvironmentVariable("Path", "Machine")
[Environment]::SetEnvironmentVariable("Path", "$current;C:\Tools\cloak", "Machine")
```

## 6. Restart terminal

Close and reopen PowerShell or CMD.

## 7. Use it anywhere

```powershell
cloak
```