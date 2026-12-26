package appui

import (
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"orbit/internal/core/lsp"
	"orbit/internal/lang"
	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// projectLSPInfo returns the language-server entry for a new-project template,
// if its language has a configured server. The cached tool list provides the
// installed path and runnable install command.
func projectLSPInfo(kindID string) (orbit.LSPToolInfo, bool) {
	id := kindID
	switch kindID {
	case "golib":
		id = "go"
	case "web":
		id = "html"
	case "empty", "":
		return orbit.LSPToolInfo{}, false
	}
	if _, l := lang.ServerFor(id); l == nil {
		return orbit.LSPToolInfo{}, false
	}
	for _, info := range *langToolList.Peek() {
		if info.Language == id || info.LanguageID == id {
			return info, true
		}
	}
	entries := lang.ServerCommandsFor(id)
	if len(entries) == 0 {
		return orbit.LSPToolInfo{}, false
	}
	e := entries[0]
	info := orbit.LSPToolInfo{
		Language:    id,
		LanguageID:  id,
		Name:        e.Command,
		DisplayName: lang.Label(id),
		InstallHint: e.Install,
		Args:        e.Args,
	}
	if l := lang.ByID(id); l != nil && l.Name != "" {
		info.DisplayName = l.Name
	}
	if lsp.IsInstallCommand(e.Install) {
		info.InstallCmd = e.Install
	}
	return info, true
}

// projectKind describes one entry of the left project-type list on the
// "new project" page. iconKey is an OpenIDEA icon name resolved through
// expuiPath, so the entries render in JetBrains' own colors.
type projectKind struct {
	id         string
	label      string
	group      string
	iconKey    string
	desc       string
	sampleHint string
}

var projectKinds = []projectKind{
	{id: "go", label: "Go 应用", group: "Go", iconKey: "file-go",
		desc: "生成 go.mod 与可直接运行的 main.go", sampleHint: "写入一个打印 Hello 的 main 包"},
	{id: "golib", label: "Go 库", group: "Go", iconKey: "file-gomod",
		desc: "生成 go.mod、导出示例函数与测试", sampleHint: "写入 Greeting 函数与单元测试"},
	{id: "python", label: "Python 应用", group: "语言", iconKey: "file-python",
		desc: "生成可执行的 main.py", sampleHint: "写入打印 Hello 的入口函数"},
	{id: "rust", label: "Rust 应用", group: "语言", iconKey: "file-rust",
		desc: "生成 Cargo.toml 与 src/main.rs，可直接 cargo run", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "typescript", label: "TypeScript / Node", group: "语言", iconKey: "file-ts",
		desc: "生成 package.json、tsconfig.json 与 src/index.ts", sampleHint: "写入打印 Hello 的入口脚本"},
	{id: "javascript", label: "JavaScript / Node", group: "语言", iconKey: "file-js",
		desc: "生成 package.json 与 index.js，可直接 node index.js", sampleHint: "写入打印 Hello 的入口脚本"},
	{id: "java", label: "Java 应用", group: "语言", iconKey: "file-java",
		desc: "生成 Maven 项目与 Main.java 入口类", sampleHint: "写入打印 Hello 的 main 方法"},
	{id: "kotlin", label: "Kotlin 应用", group: "语言", iconKey: "file-kotlin",
		desc: "生成 src/Main.kt 与 Gradle 构建脚本", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "csharp", label: "C# 应用", group: "语言", iconKey: "file-csharp",
		desc: "生成 .NET 项目文件与 Program.cs", sampleHint: "写入打印 Hello 的顶级语句"},
	{id: "swift", label: "Swift 应用", group: "语言", iconKey: "file-swift",
		desc: "生成可执行的 main.swift", sampleHint: "写入打印 Hello 的入口代码"},
	{id: "dart", label: "Dart 应用", group: "语言", iconKey: "file-dart",
		desc: "生成 pubspec.yaml 与 bin/main.dart", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "ruby", label: "Ruby 脚本", group: "语言", iconKey: "file-ruby",
		desc: "生成 main.rb 入口脚本", sampleHint: "写入打印 Hello 的脚本"},
	{id: "php", label: "PHP 应用", group: "语言", iconKey: "file-php",
		desc: "生成 index.php 入口页面", sampleHint: "输出 Hello 文本"},
	{id: "lua", label: "Lua 脚本", group: "语言", iconKey: "file-lua",
		desc: "生成 main.lua 脚本", sampleHint: "写入 print(\"Hello, Orbit!\")"},
	{id: "scala", label: "Scala 应用", group: "语言", iconKey: "file-scala",
		desc: "生成 Main.scala 入口对象", sampleHint: "写入打印 Hello 的 main 方法"},
	{id: "elixir", label: "Elixir 脚本", group: "语言", iconKey: "file-elixir",
		desc: "生成 main.exs 脚本", sampleHint: "写入 IO.puts 示例"},
	{id: "haskell", label: "Haskell 应用", group: "语言", iconKey: "file-haskell",
		desc: "生成 Main.hs 入口模块", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "julia", label: "Julia 脚本", group: "语言", iconKey: "file-julia",
		desc: "生成 main.jl 脚本", sampleHint: "写入 println 示例"},
	{id: "r", label: "R 脚本", group: "语言", iconKey: "file-r",
		desc: "生成 main.R 脚本", sampleHint: "写入 cat 输出示例"},
	{id: "c", label: "C 应用", group: "系统", iconKey: "file-c",
		desc: "生成 main.c 与 Makefile", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "cpp", label: "C++ 应用", group: "系统", iconKey: "file-cpp",
		desc: "生成 main.cpp 与 CMakeLists.txt", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "zig", label: "Zig 应用", group: "系统", iconKey: "file-zig",
		desc: "生成 build.zig 与 src/main.zig", sampleHint: "写入打印 Hello 的 main 函数"},
	{id: "shellscript", label: "Shell 脚本", group: "脚本", iconKey: "file-shell",
		desc: "生成 main.sh 启动脚本", sampleHint: "写入 echo 示例"},
	{id: "powershell", label: "PowerShell 脚本", group: "脚本", iconKey: "file-powershell",
		desc: "生成 main.ps1 脚本", sampleHint: "写入 Write-Host 示例"},
	{id: "sql", label: "SQL 脚本", group: "脚本", iconKey: "file-sql",
		desc: "生成 schema.sql 脚本", sampleHint: "写入建表与查询示例"},
	{id: "web", label: "Web 前端", group: "Web", iconKey: "file-html",
		desc: "生成 index.html、styles.css 与 app.js", sampleHint: "在页面中显示 Hello 文本"},
	{id: "empty", label: "空项目", group: "其他", iconKey: "folder",
		desc: "只创建项目目录与可选的 Git 仓库，不生成源码", sampleHint: ""},
}

func newProjectKind(id string) projectKind {
	for _, k := range projectKinds {
		if k.id == id {
			return k
		}
	}
	return projectKinds[0]
}

// projectFile is one generated file of a project template.
type projectFile struct {
	Path    string
	Content string
}

func projectSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
			dash = false
		case r == '-' || r == ' ' || r == '.':
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "my-app"
	}
	return out
}

func goPackageName(slug string) string {
	var b strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		out = "app"
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "pkg" + out
	}
	return out
}

// resolvedGoModule returns the module directive: the field when given,
// otherwise a neutral example.com/<slug> path.
func resolvedGoModule(module, slug string) string {
	module = strings.TrimSpace(module)
	if module == "" {
		module = "example.com/" + slug
	}
	return module
}

func gitignoreFor(kind string) string {
	base := ".idea/\n.DS_Store\nThumbs.db\n"
	switch kind {
	case "go", "golib":
		base += "/bin/\n*.exe\n*.test\n"
	case "python":
		base += "__pycache__/\n*.pyc\n.venv/\n"
	case "rust":
		base += "/target\n"
	case "typescript", "javascript":
		base += "node_modules/\ndist/\n"
	case "java", "kotlin", "scala":
		base += "target/\nbuild/\n.gradle/\n*.class\n*.jar\n"
	case "csharp":
		base += "bin/\nobj/\n"
	case "c", "cpp":
		base += "build/\n*.o\n*.obj\n*.exe\n*.out\n"
	case "zig":
		base += ".zig-cache/\nzig-out/\n"
	case "swift":
		base += ".build/\n*.o\n"
	case "dart":
		base += ".dart_tool/\nbuild/\n"
	case "ruby":
		base += ".bundle/\nvendor/bundle/\n"
	case "php":
		base += "vendor/\n"
	case "elixir":
		base += "_build/\ndeps/\n"
	case "haskell":
		base += "dist-newstyle/\n*.hi\n*.o\n"
	}
	return base
}

// buildProjectFiles returns the files a new project of kind gets, in the
// order shown by the template preview.
func buildProjectFiles(kind, name, module string, sample, gitInit bool) []projectFile {
	slug := projectSlug(name)
	var files []projectFile
	add := func(path, content string) {
		files = append(files, projectFile{Path: path, Content: content})
	}
	sampleText := func(withSample, without string) string {
		if sample {
			return withSample
		}
		return without
	}
	switch kind {
	case "go":
		mod := resolvedGoModule(module, slug)
		add("go.mod", fmt.Sprintf("module %s\n\ngo 1.22\n", mod))
		add("main.go", sampleText(
			"package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, Orbit!\")\n}\n",
			"package main\n\nfunc main() {}\n"))
	case "golib":
		mod := resolvedGoModule(module, slug)
		pkg := goPackageName(slug)
		add("go.mod", fmt.Sprintf("module %s\n\ngo 1.22\n", mod))
		add("lib.go", sampleText(
			fmt.Sprintf("package %s\n\n// Greeting returns a friendly greeting.\nfunc Greeting(name string) string {\n\tif name == \"\" {\n\t\treturn \"Hello from Orbit!\"\n\t}\n\treturn \"Hello, \" + name + \"!\"\n}\n", pkg),
			fmt.Sprintf("package %s\n", pkg)))
		if sample {
			add("lib_test.go", fmt.Sprintf("package %s\n\nimport \"testing\"\n\nfunc TestGreeting(t *testing.T) {\n\tif got := Greeting(\"Orbit\"); got != \"Hello, Orbit!\" {\n\t\tt.Fatalf(\"Greeting() = %%q\", got)\n\t}\n}\n", pkg))
		}
	case "python":
		add("main.py", sampleText(
			"def main() -> None:\n    print(\"Hello, Orbit!\")\n\n\nif __name__ == \"__main__\":\n    main()\n",
			"def main() -> None:\n    pass\n\n\nif __name__ == \"__main__\":\n    main()\n"))
	case "rust":
		add("Cargo.toml", fmt.Sprintf("[package]\nname = \"%s\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\n", slug))
		add("src/main.rs", sampleText(
			"fn main() {\n    println!(\"Hello, Orbit!\");\n}\n",
			"fn main() {}\n"))
	case "typescript":
		add("package.json", fmt.Sprintf("{\n  \"name\": \"%s\",\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"scripts\": {\n    \"start\": \"tsx src/index.ts\"\n  },\n  \"devDependencies\": {\n    \"tsx\": \"^4.19.0\",\n    \"typescript\": \"^5.6.0\"\n  }\n}\n", slug))
		add("tsconfig.json", "{\n  \"compilerOptions\": {\n    \"target\": \"ES2022\",\n    \"module\": \"NodeNext\",\n    \"moduleResolution\": \"NodeNext\",\n    \"strict\": true,\n    \"outDir\": \"dist\"\n  },\n  \"include\": [\"src\"]\n}\n")
		add("src/index.ts", sampleText(
			"function main(): void {\n  console.log(\"Hello, Orbit!\");\n}\n\nmain();\n",
			"function main(): void {}\n\nmain();\n"))
	case "web":
		title := html.EscapeString(strings.TrimSpace(name))
		if title == "" {
			title = "Orbit App"
		}
		add("index.html", fmt.Sprintf("<!doctype html>\n<html lang=\"en\">\n  <head>\n    <meta charset=\"UTF-8\" />\n    <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" />\n    <title>%s</title>\n    <link rel=\"stylesheet\" href=\"styles.css\" />\n  </head>\n  <body>\n    <main id=\"app\"></main>\n    <script src=\"app.js\"></script>\n  </body>\n</html>\n", title))
		add("styles.css", ":root {\n  color-scheme: dark;\n  font-family: system-ui, sans-serif;\n}\n\nbody {\n  margin: 0;\n  min-height: 100vh;\n  display: grid;\n  place-items: center;\n  background: #1e1f22;\n  color: #dfe1e5;\n}\n\n#app {\n  padding: 2rem 3rem;\n  border-radius: 12px;\n  background: #2b2d30;\n  box-shadow: 0 12px 32px rgb(0 0 0 / 35%);\n}\n")
		add("app.js", sampleText(
			"const app = document.querySelector(\"#app\");\nif (app) {\n  app.textContent = \"Hello, Orbit!\";\n}\n",
			"// Entry script of the generated page.\n"))
	case "javascript":
		add("package.json", fmt.Sprintf("{\n  \"name\": \"%s\",\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"type\": \"module\",\n  \"scripts\": {\n    \"start\": \"node index.js\"\n  }\n}\n", slug))
		add("index.js", sampleText(
			"console.log(\"Hello, Orbit!\");\n",
			"// Entry script.\n"))
	case "java":
		add("pom.xml", fmt.Sprintf("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<project xmlns=\"http://maven.apache.org/POM/4.0.0\"\n         xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\"\n         xsi:schemaLocation=\"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\">\n  <modelVersion>4.0.0</modelVersion>\n  <groupId>com.example</groupId>\n  <artifactId>%s</artifactId>\n  <version>1.0.0</version>\n  <properties>\n    <maven.compiler.source>17</maven.compiler.source>\n    <maven.compiler.target>17</maven.compiler.target>\n    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>\n  </properties>\n</project>\n", slug))
		add("src/main/java/Main.java", sampleText(
			"public class Main {\n    public static void main(String[] args) {\n        System.out.println(\"Hello, Orbit!\");\n    }\n}\n",
			"public class Main {\n    public static void main(String[] args) {\n    }\n}\n"))
	case "kotlin":
		add("settings.gradle.kts", fmt.Sprintf("rootProject.name = \"%s\"\n", slug))
		add("build.gradle.kts", "plugins {\n    kotlin(\"jvm\") version \"2.0.21\"\n    application\n}\n\nrepositories {\n    mavenCentral()\n}\n\napplication {\n    mainClass.set(\"MainKt\")\n}\n")
		add("src/Main.kt", sampleText(
			"fun main() {\n    println(\"Hello, Orbit!\")\n}\n",
			"fun main() {\n}\n"))
	case "csharp":
		add("App.csproj", fmt.Sprintf("<Project Sdk=\"Microsoft.NET.Sdk\">\n  <PropertyGroup>\n    <OutputType>Exe</OutputType>\n    <TargetFramework>net8.0</TargetFramework>\n    <ImplicitUsings>enable</ImplicitUsings>\n    <Nullable>enable</Nullable>\n    <RootNamespace>%s</RootNamespace>\n  </PropertyGroup>\n</Project>\n", goPackageName(slug)))
		add("Program.cs", sampleText(
			"Console.WriteLine(\"Hello, Orbit!\");\n",
			"// Entry point of the application.\n"))
	case "swift":
		add("main.swift", sampleText(
			"print(\"Hello, Orbit!\")\n",
			"// Entry point of the application.\n"))
	case "dart":
		add("pubspec.yaml", fmt.Sprintf("name: %s\ndescription: A Dart application generated by Orbit.\npublish_to: none\n\nenvironment:\n  sdk: \">=3.0.0 <4.0.0\"\n", goPackageName(slug)))
		add("bin/main.dart", sampleText(
			"void main() {\n  print('Hello, Orbit!');\n}\n",
			"void main() {}\n"))
	case "ruby":
		add("main.rb", sampleText(
			"#!/usr/bin/env ruby\n\nputs 'Hello, Orbit!'\n",
			"#!/usr/bin/env ruby\n"))
	case "php":
		add("index.php", sampleText(
			"<?php\n\necho \"Hello, Orbit!\\n\";\n",
			"<?php\n\n// Entry point of the application.\n"))
	case "lua":
		add("main.lua", sampleText(
			"print(\"Hello, Orbit!\")\n",
			"-- Entry script of the application.\n"))
	case "scala":
		add("build.sbt", fmt.Sprintf("name := \"%s\"\nversion := \"0.1.0\"\nscalaVersion := \"3.3.3\"\n", slug))
		add("Main.scala", sampleText(
			"object Main extends App {\n  println(\"Hello, Orbit!\")\n}\n",
			"object Main extends App {\n}\n"))
	case "elixir":
		add("main.exs", sampleText(
			"IO.puts(\"Hello, Orbit!\")\n",
			"# Entry script of the application.\n"))
	case "haskell":
		add("Main.hs", sampleText(
			"main :: IO ()\nmain = putStrLn \"Hello, Orbit!\"\n",
			"main :: IO ()\nmain = pure ()\n"))
	case "julia":
		add("main.jl", sampleText(
			"println(\"Hello, Orbit!\")\n",
			"# Entry script of the application.\n"))
	case "r":
		add("main.R", sampleText(
			"cat(\"Hello, Orbit!\\n\")\n",
			"# Entry script of the application.\n"))
	case "c":
		add("Makefile", fmt.Sprintf("CC ?= cc\nCFLAGS ?= -Wall -Wextra -O2\n\nall: %s\n\n%s: main.c\n\t$(CC) $(CFLAGS) -o $@ $<\n\nclean:\n\trm -f %s\n", slug, slug, slug))
		add("main.c", sampleText(
			"#include <stdio.h>\n\nint main(void) {\n    printf(\"Hello, Orbit!\\n\");\n    return 0;\n}\n",
			"#include <stdio.h>\n\nint main(void) {\n    return 0;\n}\n"))
	case "cpp":
		add("CMakeLists.txt", fmt.Sprintf("cmake_minimum_required(VERSION 3.20)\nproject(%s LANGUAGES CXX)\n\nset(CMAKE_CXX_STANDARD 17)\nset(CMAKE_CXX_STANDARD_REQUIRED ON)\n\nadd_executable(%s main.cpp)\n", slug, slug))
		add("main.cpp", sampleText(
			"#include <iostream>\n\nint main() {\n    std::cout << \"Hello, Orbit!\" << std::endl;\n    return 0;\n}\n",
			"#include <iostream>\n\nint main() {\n    return 0;\n}\n"))
	case "zig":
		add("build.zig", fmt.Sprintf("const std = @import(\"std\");\n\npub fn build(b: *std.Build) void {\n    const target = b.standardTargetOptions(.{});\n    const optimize = b.standardOptimizeOption(.{});\n\n    const exe = b.addExecutable(.{\n        .name = \"%s\",\n        .root_source_file = b.path(\"src/main.zig\"),\n        .target = target,\n        .optimize = optimize,\n    });\n    b.installArtifact(exe);\n}\n", slug))
		add("src/main.zig", sampleText(
			"const std = @import(\"std\");\n\npub fn main() !void {\n    std.debug.print(\"Hello, Orbit!\\n\", .{});\n}\n",
			"pub fn main() void {}\n"))
	case "shellscript":
		add("main.sh", sampleText(
			"#!/usr/bin/env bash\nset -euo pipefail\n\necho \"Hello, Orbit!\"\n",
			"#!/usr/bin/env bash\nset -euo pipefail\n"))
	case "powershell":
		add("main.ps1", sampleText(
			"Write-Host \"Hello, Orbit!\"\n",
			"# Entry script of the application.\n"))
	case "sql":
		add("schema.sql", sampleText(
			"-- Example schema and query\nCREATE TABLE IF NOT EXISTS greetings (\n    id INTEGER PRIMARY KEY,\n    message TEXT NOT NULL\n);\n\nINSERT INTO greetings (message) VALUES ('Hello, Orbit!');\nSELECT * FROM greetings;\n",
			"-- Database schema.\n"))
	}
	if gitInit {
		add(".gitignore", gitignoreFor(kind))
	}
	return files
}

func projectEntryFile(kind string) string {
	switch kind {
	case "go":
		return "main.go"
	case "golib":
		return "lib.go"
	case "python":
		return "main.py"
	case "rust":
		return "src/main.rs"
	case "typescript":
		return "src/index.ts"
	case "javascript":
		return "index.js"
	case "java":
		return "src/main/java/Main.java"
	case "kotlin":
		return "src/Main.kt"
	case "csharp":
		return "Program.cs"
	case "swift":
		return "main.swift"
	case "dart":
		return "bin/main.dart"
	case "ruby":
		return "main.rb"
	case "php":
		return "index.php"
	case "lua":
		return "main.lua"
	case "scala":
		return "Main.scala"
	case "elixir":
		return "main.exs"
	case "haskell":
		return "Main.hs"
	case "julia":
		return "main.jl"
	case "r":
		return "main.R"
	case "c":
		return "main.c"
	case "cpp":
		return "main.cpp"
	case "zig":
		return "src/main.zig"
	case "shellscript":
		return "main.sh"
	case "powershell":
		return "main.ps1"
	case "sql":
		return "schema.sql"
	case "web":
		return "index.html"
	}
	return ""
}

// projectNameIssue validates the project name and target location the way
// the service does, so the page can show the problem before submitting.
func projectNameIssue(parent, name string) string {
	if name == "." || name == ".." || strings.ContainsAny(name, `<>:"/\|?*`) {
		return "项目名称不能包含 < > : \" / \\ | ? * 等字符"
	}
	if parent == "" {
		return "请选择项目位置"
	}
	if st, err := os.Stat(parent); err != nil || !st.IsDir() {
		return "项目位置不是有效目录"
	}
	if _, err := os.Stat(filepath.Join(parent, name)); err == nil {
		return "该位置已存在同名文件夹，请更换名称或位置"
	}
	return ""
}

// openNewProjectDialog opens the full-page new-project dialog with fresh
// fields. Every entry point of the app funnels through here.
func (a *App) openNewProjectDialog() {
	a.dlgInput.Set("")
	a.dlgTarget.Set(a.home)
	a.dlgGitInit.Set(true)
	a.newProjectType.Set("go")
	a.newProjectModule.Set("")
	a.newProjectQuery.Set("")
	a.newProjectSample.Set(true)
	a.lspToolsSync()
	a.newProjectOpen.Set(true)
}

// newProjectDialog renders the IntelliJ IDEA style new-project page: a
// searchable project-type sidebar on the left and the location settings
// and template preview on the right.
func (a *App) newProjectDialog() {
	ui.DialogBase(a.newProjectOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(dialogBackdropColor()))
		panel.Style(
			s.Width(860), s.Height(624), s.Padding(0), s.Gap(0), s.Radius(14),
			s.Background(cPopup), s.BorderWidth(1), s.BorderColor(cBorderStrong),
			s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 70, Spread: -8, Color: s.RGBA(0, 0, 0, 0.6)}),
			s.Enter(s.Opacity(0), s.Y(10), s.Scale(0.98)),
			s.Exit(s.Opacity(0), s.Scale(0.97)),
			uiMotion,
		)
		// top bar
		ui.Row().
			Style(s.Width(s.Fill), s.Height(46), s.PaddingLeft(16), s.PaddingRight(10), s.Gap(9),
				s.Align(s.Center), s.BorderWidth(0), s.Background(cPopup)).
			Children(func() {
				ui.Box().
					Style(s.Width(24), s.Height(24), s.Radius(6), s.Background(cSelected),
						s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						iconEl(expuiBase("openidea/toolwindows/project@20x20"), 15, cAccent)
					})
				ui.Text("新建项目").
					Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
				ui.Spacer().Style(s.Grow(1))
				toolButton("x", "关闭", false, func() { a.newProjectOpen.Set(false) })
			})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorder))
		// body
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			// left: project types
			ui.Column().
				Style(s.Width(212), s.Height(s.Fill), s.MinHeight(0), s.Background(cFrame), s.Padding(8), s.Gap(8)).
				Children(func() {
					ui.Row().
						Style(s.Width(s.Fill), s.Height(32), s.PaddingX(9), s.Radius(7), s.Gap(7),
							s.Align(s.Center), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
							s.Hover(s.BorderColor(cBorderStrong)), motionFast).
						Children(func() {
							iconEl("search", 13, cTextFaint)
							ui.TextInputBase(a.newProjectQuery).
								Placeholder("搜索项目类型").
								Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(20), s.Padding(0),
									s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(12), s.TextColor(cText))
							ui.Show(func() bool { return a.newProjectQuery.Get() != "" }, func() {
								ui.Box().
									Style(s.Width(18), s.Height(18), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
										s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover))).
									OnClick(func() { a.newProjectQuery.Set("") }).
									Children(func() { iconEl("x", 11, cTextMuted) })
							})
						})
					ui.ScrollView().
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).
						Children(func() {
							ui.Column().
								Style(s.Width(s.Fill), s.Gap(2), s.PaddingBottom(6)).
								Children(func() {
									ui.Dynamic(func() { a.newProjectKindList() })
								})
						})
				})
			ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorder))
			// right: settings / template
			ui.Column().
				Style(s.Grow(1), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Background(cPopup)).
				Children(func() {
					ui.ScrollView().
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
							s.PaddingLeft(22), s.PaddingRight(22), s.PaddingTop(18), s.PaddingBottom(18)).
						Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
								// page heading
								ui.Dynamic(func() {
									kind := newProjectKind(a.newProjectType.Get())
									ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
										ui.Text("新建 "+kind.label).
											Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.LetterSpacing(-0.2))
										ui.Text(kind.desc).
											Style(s.FontSize(12), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
									})
								})
								// location card
								a.newProjectSection("位置", func() {
									ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
										ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
											a.newProjectLabel("项目名称")
											dialogFieldField(a.dlgInput, "例如 my-app", a.submitNewProject)
										})
										ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
											a.newProjectLabel("项目位置")
											a.newProjectLocationRow()
										})
										ui.Dynamic(func() {
											parent := strings.TrimSpace(a.dlgTarget.Get())
											name := strings.TrimSpace(a.dlgInput.Get())
											issue := ""
											target := parent
											if name != "" {
												target = filepath.Join(parent, name)
												issue = projectNameIssue(parent, name)
											} else if parent == "" {
												issue = "请选择项目位置"
											}
											if issue != "" {
												ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
													iconEl("circle-alert", 12, cDanger)
													ui.Text(issue).Style(s.FontSize(11.5), s.TextColor(cDanger), s.NoWrap(true), s.Ellipsis("…"))
												})
												return
											}
											ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
												iconEl("folder", 12, cTextFaint)
												ui.Text("将创建在 "+target).
													Style(s.FontSize(11.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…")).
													Tooltip(target)
											})
										})
									})
								})
								// project settings card
								a.newProjectSection("项目设置", func() {
									ui.DynamicOn(func() string { return a.newProjectType.Get() }, func(id string) {
										kind := newProjectKind(id)
										ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
											switch id {
											case "go", "golib":
												ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
													a.newProjectLabel("模块路径")
													ui.TextInputBase(a.newProjectModule).
														Placeholder(func() string {
															return "example.com/" + projectSlug(a.dlgInput.Get())
														}).
														OnSubmit(a.submitNewProject).
														Style(s.Width(s.Fill), s.Height(34), s.MinHeight(0), s.PaddingY(0), s.PaddingX(10),
															s.Radius(8), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
															s.FontSize(12.5), s.TextColor(cText), s.Focused(s.BorderColor(cAccent)))
													ui.Text("写入 go.mod 的 module 指令，留空将使用 example.com/项目名").
														Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
												})
											case "rust":
												a.newProjectInfo("包名", projectSlug(a.dlgInput.Peek()), "Cargo.toml 中的 package.name")
											case "typescript":
												a.newProjectInfo("包名", projectSlug(a.dlgInput.Peek()), "package.json 中的 name")
											case "python":
												a.newProjectInfo("入口文件", "main.py", "使用 python main.py 运行")
											case "web":
												a.newProjectInfo("入口文件", "index.html", "纯静态页面，无需构建步骤")
											default:
												if kind.id == "empty" {
													ui.Text("空项目不会生成任何源码文件。").
														Style(s.FontSize(12), s.TextColor(cTextMuted))
												} else if entry := projectEntryFile(kind.id); entry != "" {
													a.newProjectInfo("入口文件", entry, "从该文件开始编写代码")
												}
											}
											if kind.id != "empty" {
												checkRow(a.newProjectSample, "添加示例代码", kind.sampleHint)
											}
											ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
											checkRow(a.dlgGitInit, "初始化 Git 仓库", "生成 .gitignore 并执行 git init")
										})
									})
								})
								// language server for the selected template
								a.newProjectSection("语言服务", func() {
									ui.Dynamic(func() {
										kindID := a.newProjectType.Get()
										info, ok := projectLSPInfo(kindID)
										if !ok {
											ui.Row().Style(s.Width(s.Fill), s.Padding(10), s.Gap(9), s.Align(s.Center)).Children(func() {
												iconEl("file-code", 15, cTextSecond)
												ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
													ui.Text("无需额外语言服务器").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
													ui.Text("Orbit 内置该语言的语法高亮、注释与缩进规则；也可在设置中手动配置外部服务器").
														Style(s.FontSize(11), s.TextColor(cTextMuted))
												})
											})
											return
										}
										running := langToolRunning.Get()
										errMsg := langToolErr.Get()
										row := func() {
											ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(7)).Children(func() {
												ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
													ui.Box().
														Style(s.Width(30), s.Height(30), s.Radius(8), s.Background(cInput),
															s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
														Children(func() {
															iconEl(expuiPath(langServerIconKey(info.Language)), 16, cTextSecond)
														})
													ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
														ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7), s.Align(s.Center)).Children(func() {
															ui.Text(langServerDisplayName(info.Language)).
																Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.NoWrap(true))
															ui.Text(info.Name).
																Style(s.FontSize(11), s.TextColor(cTextMuted), s.Font(fontMono),
																	s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.Ellipsis("…"))
															if info.InstallHint != "" {
																ui.Text(func() string {
																	if info.Installed {
																		return "已安装"
																	}
																	return "未安装"
																}()).Style(s.FontSize(10.5), s.Dynamic(func() s.Attr {
																	if info.Installed {
																		return s.TextColor(cSuccess)
																	}
																	return s.TextColor(cTextMuted)
																}))
															}
														})
														ui.Text(func() string {
															if info.InstallHint != "" && !info.Installed {
																return info.InstallHint
															}
															if info.Installed {
																return "打开对应语言的文件时会自动启动"
															}
															return "打开对应语言的文件时按需启动"
														}).Style(s.FontSize(11), s.TextColor(cTextMuted), s.Width(s.Fill), s.MinWidth(0),
															s.NoWrap(true), s.Ellipsis("…")).Tooltip(info.InstallHint)
													})
													if running == info.Language {
														ui.Row().
															Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Gap(6), s.Align(s.Center),
																s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder)).
															Children(func() {
																iconEl("loader-circle", 12, cAccent)
																ui.Text("安装中…").Style(s.FontSize(11.5), s.TextColor(cTextSecond))
															})
													} else if info.Installed {
														ui.Row().
															Style(s.Height(26), s.PaddingX(9), s.Radius(7), s.Gap(5), s.Align(s.Center),
																s.Background(s.RGBA(87, 170, 90, 0.14))).
															Children(func() {
																ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(cSuccess))
																ui.Text("已就绪").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cSuccess))
															})
													} else if info.InstallCmd != "" {
														ui.Box().
															Style(s.Height(28), s.PaddingX(13), s.Radius(7), s.Background(cAccent),
																s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
																s.Hover(s.Background(cAccentHover)), s.Pressed(s.Background(cAccentPress)), motionFast).
															Tooltip("运行: " + info.InstallCmd).
															OnClick(func() { a.installLanguageServer(info.Language) }).
															Children(func() {
																ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
																	iconEl("arrow-down", 12, cWhite)
																	ui.Text("安装语言服务器").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cWhite))
																})
															})
													} else {
														ui.Box().
															Style(s.Height(26), s.PaddingX(9), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
																s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder)).
															Children(func() {
																ui.Text("需手动安装").Style(s.FontSize(11), s.TextColor(cTextMuted))
															})
													}
												})
												if running == info.Language && info.InstallCmd != "" {
													ui.Text(info.InstallCmd).Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(cTextMuted),
														s.NoWrap(true), s.Ellipsis("…")).Tooltip(info.InstallCmd)
												}
												if errMsg != "" && running == "" && !info.Installed {
													ui.Text(errMsg).Style(s.FontSize(11), s.TextColor(cDanger), s.Width(s.Fill))
												}
											})
										}
										row()
									})
								})
								// template thumbnail: a miniature code window of the
								// generated entry file, like IDEA/Trae template cards.
								a.newProjectSection("模板预览", func() {
									ui.Dynamic(func() {
										kindID := a.newProjectType.Get()
										files := buildProjectFiles(kindID, a.dlgInput.Peek(), a.newProjectModule.Peek(), a.newProjectSample.Get(), a.dlgGitInit.Get())
										entry := projectEntryFile(kindID)
										body, fname := "", ""
										for _, f := range files {
											if f.Path == entry || fname == "" {
												if f.Path == entry {
													body, fname = f.Content, f.Path
													break
												}
											}
										}
										if body == "" && len(files) > 0 {
											body, fname = files[0].Content, files[0].Path
										}
										if body == "" {
											ui.Text("选择项目类型后可预览生成代码").
												Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(4))
											return
										}
										lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
										maxLines := 9
										more := 0
										if len(lines) > maxLines {
											more = len(lines) - maxLines
											lines = lines[:maxLines]
										}
										ui.Column().
											Style(s.Width(s.Fill), s.Radius(9), s.Overflow(s.Clip),
												s.Background(editorBg()), s.BorderWidth(1), s.BorderColor(cBorder)).
											Children(func() {
												ui.Row().
													Style(s.Width(s.Fill), s.Height(28), s.PaddingX(10), s.Gap(7), s.Align(s.Center),
														s.Background(cElev), s.BorderWidth(0, 0, 1, 0), s.BorderColor(cBorderSubtle)).
													Children(func() {
														iconEl(expuiBase(fileIconBase(filepath.Base(fname))), 13, cLink)
														ui.Text(fname).Style(s.FontSize(11.5), s.TextColor(cTextSecond), s.NoWrap(true))
														ui.Spacer().Style(s.Grow(1))
														ui.Text("示例代码").Style(s.FontSize(10.5), s.TextColor(cTextFaint))
													})
												ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(1)).Children(func() {
													for i, ln := range lines {
														i, ln := i, ln
														ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10)).Children(func() {
															ui.Text(fmt.Sprint(i+1)).
																Style(s.FontSize(11), s.Font(fontMono), s.TextColor(cTextFaint),
																	s.Width(18), s.Align(s.End), s.Shrink(0))
															col := cTextSecond
															trimmed := strings.TrimSpace(ln)
															if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
																col = cTextFaint
															}
															ui.Text(ln).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(col), s.NoWrap(true), s.Ellipsis("…"))
														})
													}
													if more > 0 {
														ui.Text(fmt.Sprintf("… 其余 %d 行", more)).
															Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.PaddingLeft(28))
													}
												})
											})
									})
								})
								// template preview
								a.newProjectSection("将创建的文件", func() {
									ui.Column().
										Style(s.Width(s.Fill), s.Padding(8), s.Gap(2)).
										Children(func() {
											ui.Dynamic(func() {
												cwd := a.dlgTarget.Peek()
												files := buildProjectFiles(a.newProjectType.Get(), a.dlgInput.Peek(),
													a.newProjectModule.Peek(), a.newProjectSample.Get(), a.dlgGitInit.Get())
												if len(files) == 0 {
													ui.Text("不生成文件").
														Style(s.FontSize(12), s.TextColor(cTextFaint), s.PaddingLeft(6), s.PaddingY(4))
													return
												}
												for _, f := range files {
													ui.Row().
														Style(s.Width(s.Fill), s.Height(26), s.PaddingX(6), s.Radius(6), s.Gap(8),
															s.Align(s.Center), s.Hover(s.Background(cHover))).
														Tooltip(pathJoin(cwd, projectSlug(a.dlgInput.Peek()), f.Path)).
														Children(func() {
															iconEl(expuiPath(treeFileIcon(filepath.Base(f.Path))), 14, cTextMuted)
															ui.Text(f.Path).
																Style(s.FontSize(12), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
														})
												}
											})
										})
								})
							})
						})
				})
		})
		// footer
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorder))
		ui.Row().
			Style(s.Width(s.Fill), s.Height(54), s.PaddingLeft(18), s.PaddingRight(16), s.Gap(8), s.Align(s.Center)).
			Children(func() {
				ui.Text(func() string {
					kind := newProjectKind(a.newProjectType.Get())
					return kind.group + " · " + kind.label
				}).Style(s.FontSize(11.5), s.TextColor(cTextFaint))
				ui.Spacer().Style(s.Grow(1))
				buttonSecondary("", "取消", func() { a.newProjectOpen.Set(false) })
				buttonPrimary("创建", a.submitNewProject)
			})
	})
}

func pathJoin(base, name, rel string) string {
	if base == "" {
		return rel
	}
	return filepath.Join(base, name, filepath.FromSlash(rel))
}

// newProjectKindList draws the grouped entries of the type sidebar,
// filtered by the search query.
func (a *App) newProjectKindList() {
	q := strings.ToLower(strings.TrimSpace(a.newProjectQuery.Get()))
	selected := a.newProjectType.Get()
	lastGroup := ""
	found := false
	for _, k := range projectKinds {
		if q != "" && !strings.Contains(strings.ToLower(k.label+" "+k.group+" "+k.desc), q) {
			continue
		}
		if k.group != lastGroup {
			lastGroup = k.group
			ui.Text(k.group).
				Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cTextFaint),
					s.LetterSpacing(0.8), s.PaddingLeft(9), s.PaddingTop(6), s.PaddingBottom(4))
		}
		kind := k
		ui.Row().
			Style(s.Width(s.Fill), s.Height(34), s.Radius(7), s.PaddingX(8), s.Gap(9), s.Align(s.Center),
				s.Cursor(s.CursorPointer), motionFast,
				s.Hover(s.Background(cHover)),
				s.Dynamic(func() s.Attr {
					if selected == kind.id {
						return s.Background(cSelected)
					}
					return s.Background(s.Transparent)
				})).
			OnClick(func() {
				a.newProjectType.Set(kind.id)
				a.newProjectModule.Set("")
				if kind.id == "empty" {
					a.newProjectSample.Set(false)
				} else {
					a.newProjectSample.Set(true)
				}
			}).
			Children(func() {
				ui.Box().
					Style(s.Width(3), s.Height(16), s.Radius(2),
						s.Dynamic(func() s.Attr {
							if selected == kind.id {
								return s.Background(cAccent)
							}
							return s.Background(s.Transparent)
						})).
					Children(func() {})
				iconEl(expuiPath(kind.iconKey), 16, cTextSecond)
				ui.Text(kind.label).
					Style(s.Grow(1), s.FontSize(12.5), s.NoWrap(true), s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							if selected == kind.id {
								return s.TextColor(cAccent)
							}
							return s.TextColor(cText)
						})).
					Tooltip(kind.desc)
			})
		found = true
	}
	if !found {
		ui.Column().
			Style(s.Width(s.Fill), s.Padding(16), s.Gap(4), s.Align(s.Center)).
			Children(func() {
				iconEl("search", 18, cTextFaint)
				ui.Text("没有匹配的项目类型").Style(s.FontSize(12), s.TextColor(cTextMuted))
				ui.Text("换个关键词试试").Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
	}
}

func (a *App) newProjectSection(title string, build func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(title).
			Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted),
				s.LetterSpacing(0.2), s.PaddingLeft(2))
		ui.Column().
			Style(s.Width(s.Fill), s.Radius(10), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorder),
				s.Padding(14), s.Gap(0)).
			Children(build)
	})
}

func (a *App) newProjectLabel(label string) ui.Element {
	return ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
}

// newProjectLocationRow shows the picked parent folder with the folder
// picker button beside it.
func (a *App) newProjectLocationRow() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Row().
			Style(s.Grow(1), s.MinWidth(0), s.Height(34), s.PaddingX(10), s.Radius(8), s.Gap(8), s.Align(s.Center),
				s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder)).
			Children(func() {
				iconEl("folder", 13, cTextMuted)
				ui.Text(func() string {
					p := a.dlgTarget.Get()
					if p == "" {
						return "选择项目位置"
					}
					return p
				}).
					Style(s.Grow(1), s.FontSize(12), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…")).
					Tooltip(a.dlgTarget.Get())
			})
		buttonSecondary("folder-open", "浏览…", func() {
			if dir := a.pickDir(); dir != "" {
				a.dlgTarget.Set(dir)
			}
		})
	})
}

// newProjectInfo is a read-only label/value line of the project settings.
func (a *App) newProjectInfo(label, value, hint string) {
	ui.Row().
		Style(s.Width(s.Fill), s.Height(30), s.Gap(10), s.Align(s.Center)).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(cTextSecond), s.Width(70))
			ui.Box().
				Style(s.Height(24), s.Radius(6), s.PaddingX(9), s.Background(cInput), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					ui.Text(value).Style(s.FontSize(11.5), s.TextColor(cTextSecond), s.Font(fontMono))
				})
			ui.Text(hint).
				Style(s.Grow(1), s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
		})
}

// submitNewProject validates the form, creates the project and writes
// the template files in the background, then opens the project.
func (a *App) submitNewProject() {
	parent := strings.TrimSpace(a.dlgTarget.Peek())
	name := strings.TrimSpace(a.dlgInput.Peek())
	if name == "" {
		a.toast("请输入项目名称")
		return
	}
	if issue := projectNameIssue(parent, name); issue != "" {
		a.toast(issue)
		return
	}
	kind := a.newProjectType.Get()
	module := a.newProjectModule.Peek()
	sample := a.newProjectSample.Peek()
	gitInit := a.dlgGitInit.Peek()
	a.newProjectOpen.Set(false)
	safeGo("appui goroutine", func() {
		st, err := a.svc.CreateProject(context.Background(), parent, name, gitInit)
		if err != nil {
			postUI(func() { a.errorToast(err) })
			return
		}
		root := ""
		if st.Project != nil {
			root = st.Project.Root
		}
		files := buildProjectFiles(kind, name, module, sample, gitInit)
		var writeErr error
		for _, f := range files {
			abs := filepath.Join(root, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				writeErr = err
				break
			}
			if err := os.WriteFile(abs, []byte(f.Content), 0o644); err != nil {
				writeErr = err
				break
			}
		}
		st = a.svc.Refresh()
		postUI(func() {
			a.applyState(st)
			a.page.Set("projects")
			if writeErr != nil {
				a.toast("项目已创建，但写入模板失败: " + writeErr.Error())
			} else {
				a.toast("已创建 " + name)
			}
			if entry := projectEntryFile(kind); entry != "" && root != "" {
				abs := filepath.Join(root, filepath.FromSlash(entry))
				if _, err := os.Stat(abs); err == nil {
					a.openFile(abs)
				}
			}
		})
	})
}
