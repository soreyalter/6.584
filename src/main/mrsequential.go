package main

//
// mrsequential.go —— 单机串行 MapReduce 演示
//
// 这不是分布式的 MapReduce，而是在一个进程里顺序执行 Map → Sort → Reduce。
// 它的作用是：帮你理解 MapReduce 的编程模型，之后再写分布式版本（mr/coordinator + mr/worker）。
//
// 编译方式（在 src/ 目录下）：
//   1. 先把 Map/Reduce 插件编译成 .so 文件：
//      go build -buildmode=plugin ../mrapps/wc.go
//   2. 再编译本文件并运行：
//      go run mrsequential.go wc.so pg*.txt
//
// JS/TS 类比：这相当于一个单线程脚本，遍历文件、调用 map 函数、收集结果、排序、调用 reduce 函数。
//           真正的 MapReduce（后面会写）相当于把 map/reduce 分发到多个 worker 进程并行执行。
//

// =====================================================================
// import —— Go 的"导入语句"
// =====================================================================
//
// Go 的 import 类似于 JS 的 `import` / `require`。
// 区别：
//   - Go 用双引号，不是单引号或反引号
//   - import 路径是相对于 module 根目录的（见 go.mod 里的 module 定义）
//   - 未使用的 import 会导致编译错误（Go 强制整洁）
//   - 用 gofmt/gofmt 格式化时，标准库和第三方库会有空行分隔
//
// JS 类比：
//   import "fmt"      ≈  import { fmt } from "fmt"     （Go 标准库）
//   import "6.5840/mr" ≈  import { mr } from "./mr"     （本项目模块）

import (
	"fmt"
	"io"
	"log"
	"os"
	"plugin"
	"sort" // 格式化 I/O，类似 console.log 但要指定格式（fmt.Printf, fmt.Fprintf 等）

	"6.5840/mr"
)

// 本项目 mr 包，定义了 KeyValue 结构体（Map 输出的键值对类型）
// Go 的插件系统：动态加载编译好的 .so 文件并调用其中的函数
// 操作系统接口：命令行参数（os.Args）、文件操作（os.Open, os.Create）
// 带时间戳的日志输出，log.Fatalf 会打印错误并退出程序
// I/O 工具函数，ioutil.ReadAll 一次性读取文件全部内容
// 排序标准库，sort.Sort 对实现 sort.Interface 的类型进行排序

// =====================================================================
// 自定义类型 + 排序接口
// =====================================================================
//
// 在 Go 中，要给某种类型排序，需要实现 sort.Interface 的三个方法：
//   Len() int          —— 返回元素个数
//   Less(i, j int) bool —— 元素 i 是否应该排在元素 j 前面
//   Swap(i, j int)     —— 交换元素 i 和 j
//
// JS 类比：
//   Go 的 sort.Interface  ≈ JS 的 array.sort((a, b) => compareFn)
//   区别：Go 需要定义一个 type 然后给它加方法，JS 直接传回调即可
//
// 下面的 ByKey 就是一个"wrapper 类型"，底层是 []mr.KeyValue 切片，
// 但我们给它加了 Len/Swap/Less 三个方法，使得 sort.Sort 可以对它排序。

type ByKey []mr.KeyValue // ByKey 是一个命名类型，底层是 []mr.KeyValue 切片

// --- 下面是 ByKey 实现 sort.Interface 的三个方法 ---
//
// 语法说明：
//   Go 的方法定义：func (接收者 类型) 方法名(参数) 返回值
//   (a ByKey) 就是"接收者"（receiver），类似 JS class 里的 this，但它是一个显式参数
//
// JS 类比：
//   class ByKey extends Array {
//     get len() { return this.length }       // Len()
//     swap(i, j) { [this[i], this[j]] = [this[j], this[i]] }  // Swap()
//     less(i, j) { return this[i].Key < this[j].Key }          // Less()
//   }

// Len 返回切片中的元素数量，直接委托给内建的 len() 函数
func (a ByKey) Len() int { return len(a) }

// Swap 交换两个位置的元素，Go 的多重赋值语法让交换一行就能完成
// 注意：这里的接收者是 ByKey（不是 *ByKey 指针），但因为底层是切片（引用类型），
// 可以直接修改内容而不需要指针接收者。切片是"引用语义"的——后面会详细遇到。
func (a ByKey) Swap(i, j int) { a[i], a[j] = a[j], a[i] }

// Less 判断 a[i] 是否应该排在 a[j] 前面，这里是小于，所以 ai 小于 aj 那么 ai 就会排在前面
// 我们按 Key 的字母序排序，这样 Map 输出的中间结果就会按 key 分组
func (a ByKey) Less(i, j int) bool { return a[i].Key < a[j].Key }

// =====================================================================
// main() —— Go 程序的入口函数
// =====================================================================
//
// Go 程序的入口永远是 package main 里的 func main()，没有参数，没有返回值。
// 命令行参数通过 os.Args 获取。
//
// JS 类比：相当于没有 async 的顶层代码，或者像 C 语言的 int main(int argc, char **argv)

func main() {

	// ----------------------------------------------------------------
	// 1. 检查命令行参数
	// ----------------------------------------------------------------
	// os.Args 是一个字符串切片（[]string），os.Args[0] 是程序名本身，
	// 所以实际参数从 os.Args[1] 开始。
	// 这里需要：程序名 + 插件 .so 文件 + 至少一个输入文件 = 至少 3 个
	if len(os.Args) < 3 {
		// fmt.Fprintf：格式化打印到指定 io.Writer
		//   os.Stderr —— 标准错误输出（类似 JS 的 console.error）
		//   os.Stdout —— 标准输出（类似 JS 的 console.log）
		fmt.Fprintf(os.Stderr, "Usage: mrsequential xxx.so inputfiles...\n")
		// os.Exit(1)：立即退出程序，返回码 1 表示失败
		os.Exit(1)
	}

	// ----------------------------------------------------------------
	// 2. 加载 Map/Reduce 插件
	// ----------------------------------------------------------------
	// Go 的 plugin 包允许运行时加载编译好的 .so 文件。
	// loadPlugin 返回两个函数：
	//   mapf  —— 类型：func(string, string) []mr.KeyValue
	//           参数：文件名, 文件内容   返回值：键值对列表
	//   reducef —— 类型：func(string, []string) string
	//           参数：key, values列表   返回值：归约后的值
	//
	// JS 类比：类似从 .so 文件里导出两个函数，类似 CommonJS require()
	// Go 用 := 做"短变量声明"——自动推断类型，相当于 JS 的 const/let
	// 区别：Go 是强类型静态语言，:= 推断的是编译期类型，运行时不会变
	mapf, reducef := loadPlugin(os.Args[1])

	// ----------------------------------------------------------------
	// 3. Map 阶段 —— 读取每个输入文件，调用 mapf，收集中间结果
	// ----------------------------------------------------------------
	// intermediate 是一个"切片"（slice），Go 中动态大小的数组。
	// make([]Type, len, cap) 创建切片；也可以用字面量 []Type{}。
	// 这里 []mr.KeyValue{} 是空切片字面量。
	//
	// JS 类比：intermediate ≈ []
	intermediate := []mr.KeyValue{}

	// os.Args[2:] 是"切片切割"（slice），取从索引 2 到末尾的所有元素。
	// Go 的 for-range 类似 JS 的 for...of：
	//   for _, filename := range os.Args[2:] { ... }
	//
	// 注意 range 返回两个值：索引 index 和 值 value。
	// _ 是"空标识符"（blank identifier），用来丢弃不需要的返回值。
	// Go 不允许声明了变量却不使用（编译错误），所以用 _ 来明确告诉编译器"我不用这个"。
	//
	// JS 类比：
	//   for (const [_, filename] of osArgs.slice(2).entries()) {}
	//   但 Go 的 _ 更常用——任何函数返回你不需要的值都可以用 _ 丢弃
	for _, filename := range os.Args[2:] {

		// os.Open：打开文件，返回 (*os.File, error)
		// Go 没有 try/catch，错误通过返回值传递。
		// 几乎所有 I/O 操作都返回 (result, error)，调用者需要检查 error。
		//
		// JS 类比：
		//   try { const file = fs.openSync(filename) } catch (err) { ... }
		file, err := os.Open(filename)
		if err != nil {
			// log.Fatalf：打印错误信息并调用 os.Exit(1)
			// %v 是 Go 的"默认格式化占位符"，类似 %s 但能处理各种类型
			log.Fatalf("cannot open %v", filename)
		}

		// ioutil.ReadAll：一次性读取整个文件内容到内存（[]byte）
		// 对于大文件不要这样做（会 OOM），教学场景 OK
		content, err := io.ReadAll(file)
		if err != nil {
			log.Fatalf("cannot read %v", filename)
		}

		// file.Close()：关闭文件句柄，释放操作系统资源
		// 生产中通常用 defer file.Close() 紧跟在 Open 后面，确保函数退出时关闭。
		// 这里写在 close 前的简单写法也行——因为出错时 log.Fatalf 会直接退进程。
		file.Close()

		// 调用 mapf：传入文件名和文件内容（string(content) 将 []byte 转为 string）
		// mapf 返回一个键值对列表，例如对 wc 插件就是：
		//   [{"hello", "1"}, {"world", "1"}, {"hello", "1"}]
		kva := mapf(filename, string(content))

		// append：向切片追加元素
		// intermediate = append(intermediate, kva...)
		//   kva... 是"展开操作符"（spread），把切片展开为多个参数
		//
		// JS 类比：
		//   intermediate = intermediate.concat(kva)
		//   或者 intermediate.push(...kva)
		intermediate = append(intermediate, kva...)
	}

	// ----------------------------------------------------------------
	// 4. 排序 —— 按 Key 排序中间结果
	// ----------------------------------------------------------------
	//
	// 为什么要排序？
	//   Map 输出的键值对是乱序的，但 Reduce 需要"同一个 key 的所有 value 放在一起"。
	//   排序后，相同的 key 会相邻排列，Reduce 阶段只需要线性扫描即可分组。
	//
	// sort.Sort(ByKey(intermediate))：
	//   把 intermediate 转换为我们的 ByKey 类型，然后排序。
	//   ByKey 实现了 sort.Interface（Len/Less/Swap），sort.Sort 会调用这些方法。
	//   这是"原地排序"，intermediate 切片本身的元素顺序被改变了。
	//
	// JS 类比：
	//   intermediate.sort((a, b) => a.Key.localeCompare(b.Key))
	sort.Sort(ByKey(intermediate))

	// ----------------------------------------------------------------
	// 5. Reduce 阶段 —— 将排序后的结果按 key 分组，每组调用一次 reducef
	// ----------------------------------------------------------------
	//
	// 输出文件名固定为 "mr-out-0"，因为这是单机版（没有多个 worker），
	// 分布式版本中每个 worker 会输出不同的 mr-out-X 文件。
	oname := "mr-out-0"

	// os.Create：创建文件（如果存在则截断为 0 长度），返回 (*os.File, error)
	// _ = os.Create(...) 中 _ 丢弃了 error 返回值——生产中不应该这样做，这里是为简单起见
	ofile, _ := os.Create(oname)

	// Reduce 核心逻辑：
	// 已经排好序的 intermediate，所有相同 key 的元素都相邻。
	// 我们需要找出每组相同 key 的区间 [i, j)，收集 values，调用 reducef。
	//
	// 举个例子，假设 intermediate 排序后是：
	//   [{"a","1"}, {"a","1"}, {"b","1"}, {"b","1"}, {"c","1"}]
	// 第一组：a, values=["1","1"] → reducef("a", ["1","1"]) → "2"
	// 第二组：b, values=["1","1"] → reducef("b", ["1","1"]) → "2"
	// 第三组：c, values=["1"]     → reducef("c", ["1"])     → "1"
	i := 0
	for i < len(intermediate) {
		// j 从 i+1 开始，向右滑动直到找到不同的 key
		j := i + 1
		for j < len(intermediate) && intermediate[j].Key == intermediate[i].Key {
			j++
		}
		// 现在 intermediate[i:j] 就是 key 相同的所有元素
		// 区间是左闭右开 [i, j)，类似 JS 的 slice(i, j)

		// 收集该 key 对应的所有 value
		values := []string{}
		for k := i; k < j; k++ {
			values = append(values, intermediate[k].Value)
		}

		// 调用 reducef，传入 key 和 values 列表，得到归约结果
		output := reducef(intermediate[i].Key, values)

		// 将结果写入输出文件，格式：key value\n
		// fmt.Fprintf(ofile, "%v %v\n", key, output)
		//   %v — 默认格式（对字符串就是原样输出）
		fmt.Fprintf(ofile, "%v %v\n", intermediate[i].Key, output)

		// 跳到下一组
		i = j
	}

	// 关闭输出文件
	ofile.Close()
}

// =====================================================================
// loadPlugin —— 从 .so 文件加载 Map 和 Reduce 函数
// =====================================================================
//
// Go 的 plugin 是编译期概念：需要先用 `go build -buildmode=plugin` 把某个包编译成 .so，
// 然后运行时用 plugin.Open 加载。
//
// 插件必须导出（首字母大写）Map 和 Reduce 两个函数：
//   func Map(filename string, contents string) []mr.KeyValue
//   func Reduce(key string, values []string) string
//
// loadPlugin 的返回值类型直接写在函数签名里（不带命名）：
//   返回 1：func(string, string) []mr.KeyValue —— 这就是 Map 函数的类型签名
//   返回 2：func(string, []string) string        —— 这就是 Reduce 函数的类型签名
//
// Go 的多返回值是个常见模式：没有例外，没有 throw，所有错误通过返回值处理。
//
// JS 类比：
//   Go 的多返回值 ≈ JS 的 `return [value, error]` 或 node 的 `(err, result)` 回调模式
//   区别：Go 是原生语法支持多返回值，不需要包装成数组/对象

func loadPlugin(filename string) (func(string, string) []mr.KeyValue, func(string, []string) string) {

	// plugin.Open(filename)：打开 .so 文件，返回一个 *plugin.Plugin 对象
	// 如果文件不存在或不是合法插件，返回 error
	p, err := plugin.Open(filename)
	if err != nil {
		log.Fatalf("cannot load plugin %v", filename)
	}

	// p.Lookup("Map")：在插件中查找名为 "Map" 的导出符号
	// 返回 interface{} 类型（等价于 JS 的 any / unknown）和一个 error
	xmapf, err := p.Lookup("Map")
	if err != nil {
		log.Fatalf("cannot find Map in %v", filename)
	}

	// 类型断言（type assertion）：xmapf.(具体类型)
	// xmapf 是 interface{}，必须"断言"成具体函数类型才能调用。
	// 语法：value.(Type) —— 如果 xmapf 不是这个类型，会 panic（类似 throw）
	//
	// JS 类比：类似于 TypeScript 的 as 断言或强制类型转换
	//   但 Go 的类型断言是运行时的，类型不对真的会 crash
	mapf := xmapf.(func(string, string) []mr.KeyValue)

	// 同样的流程获取 Reduce 函数
	xreducef, err := p.Lookup("Reduce")
	if err != nil {
		log.Fatalf("cannot find Reduce in %v", filename)
	}
	reducef := xreducef.(func(string, []string) string)

	// Go 的 return 语句可以同时返回多个值
	return mapf, reducef
}
