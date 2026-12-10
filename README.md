# ptree-cli

`ptree` prints a process tree read from procfs, filtered by process name and
depth. It is a single static binary with no runtime dependencies beyond Linux.

## Quick start

```sh
git clone https://github.com/olgaek08/ptree-cli
cd ptree-cli
go build -o ptree .
sudo ./ptree --name named --depth 2
```

Output on a host running a local resolver:

```
1 systemd (S)
`-- 812 named (S)
    |-- 819 named (S)
    `-- 824 named (S)
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--name` | empty | Case-insensitive substring matched against `Name` in the status file |
| `--depth` | `3` | Levels kept below the root pid; `-1` keeps the whole subtree |
| `--root-pid` | `1` | Pid the rendered tree is rooted at |
| `--proc` | `/proc` | procfs mount point, useful in containers and tests |
| `--json` | `false` | Emit the filtered tree as indented JSON instead of text |

## How filtering works

- A node is kept when its `Name` contains `--name`; an empty value keeps every node.
- Ancestors of a match are kept even when their own name does not match.
- `--depth` counts levels below the root pid, so `0` prints the root alone.
- Siblings are ordered by pid, matching the order of `/proc`.

## JSON output

```sh
./ptree --root-pid 812 --name named --depth 0 --json
```

```json
{
  "Proc": {
    "PID": 812,
    "PPID": 1,
    "Name": "named",
    "State": "S"
  },
  "Children": []
}
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Tree rendered |
| `1` | Bad flags, unreadable procfs, missing root pid, or no matching process |

## Tests

```sh
go test ./...
```

Requires Linux and a mounted procfs. Released under the MIT license.
