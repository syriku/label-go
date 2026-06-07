# Label-go

`label-go` 是一个使用 Go 语言编写的漫画标注与元数据管理库。它支持解析与导出 LabelPlus / LabelPlusFX 的 `.lp` 格式漫画翻译/标注文件，并提供漫画、章节、页面及标注文本的结构化管理。

## 特性

- **结构化漫画元数据**：提供 `Comic`、`Chapter`、`PageMeta` 等基础数据结构，支持与 GORM 等 ORM 框架兼容（内置 `gorm` 标签及唯一索引）。
- **LabelPlus/LabelPlusFX `.lp` 格式支持**：
  - **解析 (`ParseLp`)**：支持从 `.lp` 文本中解析自定义标签配置、页面信息、以及每个标注框的位置（归一化坐标）、标签索引和文本内容。
  - **导出 (`ExportLp`)**：支持将结构化的标注数据重新导出为标准的 `.lp` 格式文件。
- **标注管理**：提供 `label.Label` 结构，支持记录标注位置、文本、翻译状态、审核状态以及关联的页面。

## 目录结构

- [label/](file:///Users/fhyxz/Documents/programs/transmas-workspace/label-go/label): 包含标注相关的核心数据结构。
- [comic/](file:///Users/fhyxz/Documents/programs/transmas-workspace/label-go/comic): 包含漫画、章节、页面元数据以及核心的 `.lp` 解析与导出逻辑。
- [sample/](file:///Users/fhyxz/Documents/programs/transmas-workspace/label-go/sample): 存放 `.lp` 示例文件。

## 安装

```bash
go get github.com/syriku/label-go
```

## 核心数据结构

### `label.Label`

```go
type Label struct {
	Pos        [2]float32 `json:"pos"`        // 归一化坐标 [X, Y]
	Tag        int        `json:"tag"`        // 标签索引（1-based，对应 Tags 列表）
	Text       string     `json:"text"`       // 标注文本
	Translated bool       `json:"translated"` // 是否已翻译
	Reviewed   bool       `json:"reviewed"`   // 是否已审核
	Page       string     `json:"page"`       // 所属页面文件名
}
```

### `comic.WorkChapter`

```go
type WorkChapter struct {
	Chapter `json:"chapter"`
	DirName string       `json:"dir_name"`
	Pages   []PageMeta   `json:"pages"`
	Labels  label.Labels `json:"labels"`
	Tags    []string     `json:"tags"` // 章节关联的标签列表（例如 ["框内", "框外"]）
}
```

## 使用示例

### 解析 `.lp` 文件

```go
package main

import (
	"fmt"
	"os"

	"github.com/syriku/label-go/comic"
)

func main() {
	// 读取 .lp 文件内容
	contentBytes, err := os.ReadFile("path/to/file.lp")
	if err != nil {
		panic(err)
	}

	var chapter comic.WorkChapter
	// 解析 lp 格式内容
	if err := chapter.ParseLp(string(contentBytes)); err != nil {
		panic(err)
	}

	// 打印解析出的标签和标注数量
	fmt.Printf("Tags: %v\n", chapter.Tags)
	fmt.Printf("Loaded %d pages and %d labels.\n", len(chapter.Pages), len(chapter.Labels))
}
```

### 导出为 `.lp` 文件

```go
package main

import (
	"fmt"
	"os"

	"github.com/syriku/label-go/comic"
	"github.com/syriku/label-go/label"
)

func main() {
	chapter := comic.WorkChapter{
		Tags: []string{"框内", "框外"},
		Pages: []comic.PageMeta{
			{FileName: "01.jpg", Format: comic.JPG},
		},
		Labels: label.Labels{
			{
				Pos:  [2]float32{0.1588, 0.0558},
				Tag:  2, // 对应 "框外"
				Text: "你好，世界！",
				Page: "01.jpg",
			},
		},
	}

	// 导出为 lp 格式文本
	lpContent, err := chapter.ExportLp()
	if err != nil {
		panic(err)
	}

	// 保存到文件
	err = os.WriteFile("output.lp", []byte(lpContent), 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("Exported successfully!")
}
```

## 运行测试

在项目根目录下运行以下命令以执行单元测试：

```bash
go test ./...
```
