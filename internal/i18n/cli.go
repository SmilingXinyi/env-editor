package i18n

// Texts of the command line.
var (
	ErrPrefix        = def("error:", "错误：")
	ErrUnknownOption = def("unknown option: %s", "未知选项：%s")
	ErrTooManyFiles  = def("only one file can be listed", "一次只能列出一个文件")
	Usage            = def(`Usage: env-editor [-m] [file]
       env-editor keys [--json] [--var] [file]

Edit a .env file interactively (default: ./.env). Every change is saved
immediately; press u to undo.

The keys command prints every KEY and whether its value is set. Values
themselves are not printed.

Options:
  -m, --mask           hide values on start (toggle with v while running)
  -h, --help           show this help

Keys:
  --json               print JSON instead of one line per KEY
  --var                print {{KEY_value}} when the value is set

`, `用法：env-editor [-m] [文件]
       env-editor keys [--json] [--var] [文件]

交互式编辑 .env 文件（默认 ./.env）。每次改动都会立即保存，可按 u 撤销。

keys 命令列出每个 KEY，以及它的值是否已设置。不会打印值本身。

选项：
  -m, --mask           启动时隐藏值（运行中按 v 切换）
  -h, --help           显示帮助

keys：
  --json               以 JSON 输出，而不是每个 KEY 一行
  --var                值已设置时输出 {{KEY_value}}

`)
	KeysUsage = def(`Usage: env-editor keys [--json] [--var] [file]

Print every KEY in a .env file and whether its value is set (default: ./.env).
Values themselves are not printed. Commented-out lines are skipped.

Without --var, each line is KEY: <exists> or KEY: <missing>.
With --var, a set value is printed as {{KEY_value}} and an empty value is left blank.

Options:
  --json               print a JSON object instead of one line per KEY
  --var                print {{KEY_value}} when the value is set
  -h, --help           show this help

`, `用法：env-editor keys [--json] [--var] [文件]

列出 .env 文件中的每个 KEY，以及它的值是否已设置（默认 ./.env）。
不会打印值本身。被注释掉的行会跳过。

不加 --var 时，每行是 KEY: <exists> 或 KEY: <missing>。
加上 --var 时，已设置的值输出为 {{KEY_value}}，空值留空。

选项：
  --json               以 JSON 对象输出，而不是每个 KEY 一行
  --var                值已设置时输出 {{KEY_value}}
  -h, --help           显示帮助

`)
)
