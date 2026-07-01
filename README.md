# find-files

查找指定目录下相同文件的命令行工具。支持按文件内容（SHA256）、文件名、文件大小等多种方式查找重复文件，并支持批量替换文件内容。

## 安装

### 前置要求

- Go 1.26+

### 编译安装

```bash
git clone <repo-url>
cd find-files
go build -o find-files .
```

## 用法

```
find-files <目标文件夹> --file <文件路径> [--same-name] [--replace <替换文件>] [--dry-run]
find-files <目标文件夹> --sha256 <哈希值> [--name <文件名>] [--size <文件大小>] [--replace <替换文件>] [--dry-run]
find-files <目标文件夹> --name <文件名>
```

## 参数说明

| 参数 | 简写 | 说明 |
|------|------|------|
| `目标文件夹` | | （必需）要搜索的目标文件夹路径 |
| `--file` | `-f` | 指定源文件路径，在目标文件夹中查找与之内容相同的重复文件 |
| `--sha256` | `-s` | 按 SHA256 哈希值查找文件（不区分大小写） |
| `--name` | `-n` | 单独使用时查找同名文件并按 SHA256 分组；配合 `--sha256` 时作为过滤条件 |
| `--size` | | 文件大小（字节），配合 `--sha256` 使用作为过滤条件 |
| `--same-name` | | 在 `--file` 模式下要求文件名相同 |
| `--replace` | `-r` | 替换文件路径。将匹配到的文件内容替换为该文件的内容 |
| `--dry-run` | | 预览模式。配合 `--replace` 使用，仅显示操作日志而不实际执行 |

## 功能模式

### 1. `--file` 模式：根据源文件查找重复文件

根据指定文件在目标文件夹中查找与之内容相同的重复文件。遍历时先按文件大小过滤，再按文件名过滤（`--same-name` 控制），然后按 SHA256 确认，找到即输出文件路径。

```bash
# 查找与 example.txt 内容相同的所有文件
find-files ./target --file ./example.txt

# 查找与 example.txt 内容相同且文件名也相同的文件
find-files ./target --file ./example.txt --same-name
```

### 2. `--sha256` 模式：按 SHA256 哈希值查找

必须提供 `--sha256` 参数，可选提供 `--name` 和/或 `--size` 作为过滤条件。

```bash
# 仅按 SHA256 查找
find-files ./target --sha256 abc123...

# 按 SHA256 + 文件名过滤
find-files ./target --sha256 abc123... --name example.txt

# 按 SHA256 + 文件大小过滤
find-files ./target --sha256 abc123... --size 1024

# 按 SHA256 + 文件名 + 文件大小过滤
find-files ./target --sha256 abc123... --name example.txt --size 1024
```

### 3. `--name` 单独使用模式：查找同名文件并分组

仅提供 `--name` 参数时，在目标文件夹中查找所有同名文件，计算每个文件的 SHA256 哈希值，将内容相同的文件分为一组输出。

```bash
find-files ./target --name example.txt
```

输出示例：
```
搜索同名文件: 'example.txt'
────────────────────────────────────────
找到 3 个同名文件，正在计算 SHA256...

第 1 组 (SHA256: abc123...):
  ./target/backup/example.txt
  ./target/copy/example.txt

第 2 组 (SHA256: def456...):
  ./target/example.txt
  ./target/archive/example.txt

共 2 组
```

### 4. `--replace` 替换模式

将匹配到的文件内容替换为指定文件的内容，始终保留被替换文件的原文件名称，不会更改为替换文件的名称。

```bash
# 查找与 example.txt 相同的文件，并将其内容替换为 new.txt 的内容
find-files ./target --file ./example.txt --replace ./new.txt

# 按 SHA256 查找并替换
find-files ./target --sha256 abc123... --replace ./new.txt
```

### 5. `--dry-run` 预览模式

配合 `--replace` 使用，仅显示将要执行的操作日志，不实际执行文件替换。

```bash
find-files ./target --file ./example.txt --replace ./new.txt --dry-run
```

输出示例：
```
源文件: ./example.txt
替换文件: ./new.txt
模式: 预览 (--dry-run)，不会实际替换文件
文件大小: 1024 字节
SHA256: abc123...
────────────────────────────────────────
[预览] 替换: ./target/copy/example.txt (保留文件名 example.txt，内容替换为 ./new.txt)
[预览] 替换: ./target/backup/example.txt (保留文件名 example.txt，内容替换为 ./new.txt)
预览结束: 共 2 个文件将被替换（使用 --dry-run 模式，未实际执行）
```

## 版本

```
find-files 1.0.0