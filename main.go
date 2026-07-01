package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexflint/go-arg"
)

type args struct {
	Dir      string `arg:"positional,required" help:"目标文件夹路径"`
	File     string `arg:"--file,-f" help:"要查找重复文件的文件路径"`
	Sha256   string `arg:"--sha256,-s" help:"SHA256 哈希值（不区分大小写）"`
	Name     string `arg:"--name,-n" help:"仅使用 --name 时查找同名文件并按SHA256分组；配合 --sha256 时作为过滤条件"`
	Size     int64  `arg:"--size" help:"文件大小，单位字节（配合 --sha256 使用，可选）"`
	SameName bool   `arg:"--same-name" help:"文件路径模式下是否要求文件名相同"`
	Replace  string `arg:"--replace,-r" help:"替换文件路径。将匹配到的文件内容替换为该文件的内容"`
	DryRun   bool   `arg:"--dry-run" help:"预览模式。配合 --replace 使用，仅显示将要执行的操作而不实际执行替换"`
}

func (args) Version() string {
	return "find-files 1.0.0"
}

func (args) Description() string {
	return `查找指定目录下相同文件的程序

用法:
  find-files <目标文件夹> --file <文件路径> [--same-name] [--replace <替换文件>] [--dry-run]
  find-files <目标文件夹> --sha256 <哈希值> [--name <文件名>] [--size <文件大小>] [--replace <替换文件>] [--dry-run]
  find-files <目标文件夹> --name <文件名>

参数组合说明:
  --file 模式:
    根据指定文件在目标文件夹中查找与之内容相同的重复文件。
    遍历时先按文件大小过滤，再按文件名过滤（--same-name 控制），然后按 SHA256 确认，
    找到即输出文件路径。可配合 --replace 将匹配到的文件替换为指定文件的内容。

  --sha256 模式:
    必须提供 --sha256 参数，可选提供 --name 和/或 --size 作为过滤条件：
    - 仅 --sha256: 全量遍历并比对 SHA256
    - --sha256 + --name: 先按文件名过滤，再比对 SHA256
    - --sha256 + --size: 先按文件大小过滤，再比对 SHA256
    - --sha256 + --name + --size: 先按文件名和大小过滤，再比对 SHA256
    找到即输出文件路径。可配合 --replace 将匹配到的文件替换为指定文件的内容。

  --name 单独使用模式:
    仅提供 --name 参数时，在目标文件夹中查找所有同名文件，
    计算每个文件的 SHA256 哈希值，将内容相同的文件分为一组输出。

  --replace 替换说明:
    替换操作会将 --replace 指定文件的内容复制到匹配的每个文件上，
    始终保留被替换文件的原文件名称，不会更改为替换文件的名称。

  --dry-run 预览模式:
    配合 --replace 使用。仅显示将要执行的操作日志，不实际执行文件替换。`
}

func main() {
	var a args
	p := arg.MustParse(&a)

	dirInfo, err := os.Stat(a.Dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法访问目标文件夹 '%s': %v\n", a.Dir, err)
		os.Exit(1)
	}
	if !dirInfo.IsDir() {
		fmt.Fprintf(os.Stderr, "错误: '%s' 不是一个文件夹\n", a.Dir)
		os.Exit(1)
	}

	// 验证 --replace 文件存在
	if a.Replace != "" {
		replaceInfo, err := os.Stat(a.Replace)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 无法访问替换文件 '%s': %v\n", a.Replace, err)
			os.Exit(1)
		}
		if replaceInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "错误: '%s' 是一个文件夹，不能作为替换文件\n", a.Replace)
			os.Exit(1)
		}
	}

	switch {
	case a.File != "":
		runFileMode(a.Dir, a.File, a.SameName, a.Replace, a.DryRun)
	case a.Sha256 != "":
		runSha256Mode(a.Dir, a.Sha256, a.Name, a.Size, a.Replace, a.DryRun)
	case a.Name != "":
		runNameMode(a.Dir, a.Name)
	default:
		fmt.Fprintln(os.Stderr, "错误: 请指定有效的参数组合")
		p.WriteHelp(os.Stderr)
		os.Exit(1)
	}
}

// calcSHA256 计算文件的 SHA256 哈希值
func calcSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// copyFile 将 src 文件内容复制到 dst 文件
func copyFile(dst, src string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("复制内容失败: %w", err)
	}
	return nil
}

// performReplace 对匹配到的文件执行替换操作
// replacePath: 替换源文件路径
// dryRun: 预览模式，仅打印操作日志不实际执行
// 返回是否成功替换
func performReplace(matchPath, replacePath string, dryRun bool) bool {
	matchName := filepath.Base(matchPath)

	if dryRun {
		fmt.Printf("[预览] 替换: %s (保留文件名 %s，内容替换为 %s)\n", matchPath, matchName, replacePath)
		return true
	}

	// 保留原文件名，仅覆盖内容
	err := copyFile(matchPath, replacePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 替换文件 '%s' 失败: %v\n", matchPath, err)
		return false
	}
	fmt.Printf("替换: %s (保留文件名 %s，内容已更新)\n", matchPath, matchName)
	return true
}

// runFileMode --file 模式：边遍历边过滤，找到即打印路径
func runFileMode(dir, filePath string, requireSameName bool, replacePath string, dryRun bool) {
	fi, err := os.Stat(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法访问文件 '%s': %v\n", filePath, err)
		return
	}
	if fi.IsDir() {
		fmt.Fprintf(os.Stderr, "错误: '%s' 是一个文件夹\n", filePath)
		return
	}

	srcSHA, err := calcSHA256(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 计算 SHA256 失败 '%s': %v\n", filePath, err)
		return
	}
	srcAbs, _ := filepath.Abs(filePath)

	hasReplace := replacePath != ""
	if hasReplace {
		fmt.Printf("源文件: %s\n替换文件: %s\n", filePath, replacePath)
		if dryRun {
			fmt.Println("模式: 预览 (--dry-run)，不会实际替换文件")
		}
	} else {
		fmt.Printf("源文件: %s\n", filePath)
	}
	fmt.Printf("文件大小: %d 字节\nSHA256: %s\n", fi.Size(), srcSHA)
	fmt.Println(strings.Repeat("-", 40))

	found := 0
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		curAbs, _ := filepath.Abs(path)
		if curAbs == srcAbs {
			return nil
		}
		if requireSameName && d.Name() != fi.Name() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 获取元数据失败 '%s': %v\n", path, err)
			return nil
		}
		if info.Size() != fi.Size() {
			return nil
		}
		hash, err := calcSHA256(path)
		if err != nil {
			return nil
		}
		if !strings.EqualFold(hash, srcSHA) {
			return nil
		}
		found++
		if hasReplace {
			performReplace(path, replacePath, dryRun)
		} else {
			fmt.Println(path)
		}
		return nil
	})

	if found == 0 {
		fmt.Println("未找到重复文件。")
	}
}

// runNameMode --name 单独使用模式：获取所有同名文件，按 SHA256 分组
func runNameMode(dir, name string) {
	fmt.Printf("搜索同名文件: '%s'\n", name)
	fmt.Println(strings.Repeat("-", 40))

	// 收集所有同名文件路径
	type fileInfo struct {
		path string
		hash string
	}
	var files []fileInfo

	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Name() != name {
			return nil
		}
		files = append(files, fileInfo{path: path})
		return nil
	})

	if len(files) == 0 {
		fmt.Println("未找到同名文件。")
		return
	}

	fmt.Printf("找到 %d 个同名文件，正在计算 SHA256...\n\n", len(files))

	// 计算每个文件的 SHA256
	for i := range files {
		hash, err := calcSHA256(files[i].path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "警告: 计算 SHA256 失败 '%s': %v\n", files[i].path, err)
			files[i].hash = ""
		} else {
			files[i].hash = hash
		}
	}

	// 按 hash 分组
	groups := make(map[string][]string)
	hashOrder := make([]string, 0)
	for _, f := range files {
		if f.hash == "" {
			continue
		}
		if _, exists := groups[f.hash]; !exists {
			hashOrder = append(hashOrder, f.hash)
		}
		groups[f.hash] = append(groups[f.hash], f.path)
	}

	// 输出分组结果
	groupCount := 0
	for _, hash := range hashOrder {
		paths := groups[hash]
		if len(paths) < 2 {
			continue
		}
		groupCount++
		fmt.Printf("第 %d 组 (SHA256: %s):\n", groupCount, hash)
		for _, p := range paths {
			fmt.Printf("  %s\n", p)
		}
		fmt.Println()
	}

	if groupCount == 0 {
		fmt.Println("所有同名文件内容均不相同（SHA256 各不相同），未形成分组。")
		return
	}
	fmt.Printf("共 %d 组\n", groupCount)
}

// runSha256Mode --sha256 模式：边遍历边过滤，找到即打印路径
func runSha256Mode(dir, sha256Hash, name string, size int64, replacePath string, dryRun bool) {
	shaUpper := strings.ToUpper(sha256Hash)
	hasName := name != ""
	hasSize := size > 0
	hasReplace := replacePath != ""

	fmt.Printf("搜索条件: SHA256=%s", shaUpper)
	if hasName {
		fmt.Printf(" 文件名='%s'", name)
	}
	if hasSize {
		fmt.Printf(" 大小=%d 字节", size)
	}
	if hasReplace {
		fmt.Printf(" 替换文件='%s'", replacePath)
	}
	if hasReplace && dryRun {
		fmt.Printf(" (预览模式)")
	}
	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))

	found := 0
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if hasName && d.Name() != name {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 获取元数据失败 '%s': %v\n", path, err)
			return nil
		}
		if hasSize && info.Size() != size {
			return nil
		}
		hash, err := calcSHA256(path)
		if err != nil {
			return nil
		}
		if !strings.EqualFold(hash, shaUpper) {
			return nil
		}
		found++
		if hasReplace {
			performReplace(path, replacePath, dryRun)
		} else {
			fmt.Println(path)
		}
		return nil
	})

	if found == 0 {
		fmt.Printf("未找到匹配文件。\n")
	} else if dryRun {
		fmt.Printf("预览结束: 共 %d 个文件将被替换（使用 --dry-run 模式，未实际执行）\n", found)
	} else {
		fmt.Printf("共 %d 个匹配文件已处理\n", found)
	}
}
