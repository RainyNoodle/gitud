# Github Update Dependencies (gitud)

CLI tool to check Go module info and outdated dependencies

## Features

* Get module name
* Get Go version
* Detect outdated dependencies
* Supports:
    * Git clone
    * GitHub API

## Installation
```bash
  go install github.com/RainyNoodle/gitud/cmd/gitud@latest
```

## Usage
```bash
  gitud -r <repo-url> -m <method> -f <format>
```

## Example
```bash
  gitud -r https://github.com/vmware-tanzu/velero -m clone -f json
```


## Flags

| Flag | Description                 |
|------|-----------------------------|
| -f   | Format: `tabular` or `json` |
| -h   | Outputs help for ditud      |
| -m   | Method: `clone` or `api`    |
| -r   | Path to git repository      |


## Example Output
-f tabular:
```
Module Name: github.com/some-user/some-repo
Go Version: 1.25.0

Package                         Version     Update Version  Type
github.com/some/dependency      v1.0.0      v1.2.0          direct
```
