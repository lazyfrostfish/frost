package appui

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// builtinGroup is one compact table of offline completion candidates. It
// backs the local completion fallback so the suggestion popup stays useful
// even before a language server finishes indexing (or when none is
// installed): keywords, language builtins, common library functions, types
// and modules all get proper icons, details and documentation text.
type builtinGroup struct {
	kind   editor.CompletionKind
	detail string
	doc    string
	names  string
}

func keywordGroup(detail, names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionKeyword, detail: detail, names: names}
}

func typeGroup(detail, names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionType, detail: detail, names: names}
}

func funcGroup(detail, names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionFunction, detail: detail, names: names}
}

func methodGroup(detail, names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionMethod, detail: detail, names: names}
}

func constGroup(detail, names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionConstant, detail: detail, names: names}
}

func moduleGroup(names string) builtinGroup {
	return builtinGroup{kind: editor.CompletionModule, detail: "模块", names: names}
}

// builtinLangCompletions maps a normalized language id to its offline table.
var builtinLangCompletions = map[string][]builtinGroup{
	"go": {
		keywordGroup("关键字", "break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var"),
		constGroup("内置常量", "true false iota nil"),
		funcGroup("内置函数", "append cap clear close complex copy delete imag len make max min new panic print println real recover"),
		typeGroup("内置类型", "any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr"),
		funcGroup("fmt", "Println Printf Sprintf Errorf Fprintf Printf Sprint Scanf Scanln Fprintln"),
		funcGroup("strings", "Contains HasPrefix HasSuffix Split Join Replace ReplaceAll Fields TrimSpace ToLower ToUpper NewReader Repeat Count Index LastIndex"),
		funcGroup("os", "ReadFile WriteFile Open Create Remove Mkdir MkdirAll Stat Getenv Setenv LookupEnv Exit Args"),
		funcGroup("strconv", "Itoa Atoi ParseInt ParseUint FormatInt FormatFloat ParseBool Quote"),
		funcGroup("time", "Now Since Until Sleep After AfterFunc NewTimer NewTicker Parse Duration"),
		funcGroup("encoding/json", "Marshal MarshalIndent Unmarshal NewDecoder NewEncoder"),
		funcGroup("context", "Background TODO WithCancel WithTimeout WithDeadline WithValue"),
		funcGroup("path/filepath", "Join Base Ext Dir Abs Rel Glob Walk WalkDir Clean Split"),
		funcGroup("errors", "New Is As Unwrap Join"),
		funcGroup("sort", "Slice SliceStable SliceIsSorted SearchInts Strings"),
		funcGroup("net/http", "Get Post Head Handle HandleFunc ListenAndServe ServeHTTP NewRequest"),
		funcGroup("sync", "Mutex RWMutex WaitGroup Once Map Pool"),
		funcGroup("io", "Copy ReadAll WriteString ReadFile NopCloser LimitedReader"),
		funcGroup("bytes", "Buffer NewBuffer NewReader Contains Split Join Equal ToLower TrimSpace"),
		funcGroup("log", "Println Printf Fatalf Fatal Panic Print Debug"),
		builtinGroup{kind: editor.CompletionSnippet, detail: "Go 片段", doc: "$snippets", names: "iferr forr fori"},
	},
	"python": {
		keywordGroup("关键字", "False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield match case"),
		typeGroup("内置类型", "bool bytearray bytes classmethod complex dict float frozenset int list memoryview object property range reversed set slice staticmethod str super tuple type zip"),
		funcGroup("内置函数", "abs aiter all anext any ascii bin breakpoint callable chr compile delattr dir divmod enumerate eval exec filter format getattr globals hasattr hash help hex id input isinstance issubclass iter len locals map max min next oct open ord pow print repr round setattr sorted sum vars __import__"),
		methodGroup("str", "split rsplit splitlines join strip lstrip rstrip replace find rfind index rindex startswith endswith lower upper title capitalize count format format_map encode decode isdigit isalpha isalnum isspace"),
		methodGroup("list", "append extend insert remove pop clear index count sort reverse copy"),
		methodGroup("dict", "keys values items get update setdefault pop popitem clear copy fromkeys"),
		methodGroup("set", "add discard remove pop clear union intersection difference symmetric_difference issubset issuperset"),
		methodGroup("file", "read readline readlines write writelines seek tell flush close"),
		moduleGroup("os sys json re math time datetime pathlib typing dataclasses collections itertools functools asyncio subprocess logging unittest random sqlite3 http urllib csv tempfile shutil argparse"),
		builtinGroup{kind: editor.CompletionSnippet, detail: "Python 片段", doc: "$snippets", names: "def main class"},
	},
	"rust": {
		keywordGroup("关键字", "as async await break const continue crate dyn else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while"),
		typeGroup("基本类型", "bool char str i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64"),
		typeGroup("标准库类型", "Option Some None Result Ok Err Box Vec String HashMap HashSet BTreeMap Rc Arc RefCell Cell Cow PathBuf Path Duration Instant"),
		funcGroup("宏", "println print eprintln eprint format vec panic assert assert_eq assert_ne debug_assert todo unimplemented unreachable matches write writeln include_str format_args env option_env"),
		methodGroup("Iterator", "iter iter_mut into_iter map filter filter_map flat_map collect fold reduce find any all count next take skip chain zip enumerate rev cloned copied sum min max product"),
		methodGroup("Option", "is_some is_none as_ref as_mut take replace unwrap unwrap_or unwrap_or_else expect map map_or and_then or_else ok_or"),
		methodGroup("Result", "is_ok is_err ok err unwrap expect map map_err and_then or_else unwrap_or"),
		methodGroup("String", "len is_empty push push_str pop clear insert insert_str remove truncate split split_whitespace trim starts_with ends_with contains replace parse chars bytes as_str"),
		moduleGroup("std core alloc collections iter fmt io fs path time thread sync env process"),
		builtinGroup{kind: editor.CompletionSnippet, detail: "Rust 片段", doc: "$snippets", names: "fn test struct"},
	},
	"typescript": {
		keywordGroup("关键字", "abstract any as asserts async await boolean break case catch class const constructor continue debugger declare default delete do else enum export extends false finally for from function get if implements import in infer instanceof interface is keyof let namespace never new null number object of private protected public readonly return satisfies set static string super switch symbol this throw true try type typeof undefined unique unknown var void while with yield"),
		typeGroup("内置对象", "Array Object String Number Boolean Promise Map Set WeakMap WeakSet Date RegExp Error Symbol BigInt Intl JSON Math Reflect Proxy console window document globalThis"),
		funcGroup("全局函数", "fetch setTimeout setInterval clearTimeout clearInterval queueMicrotask parseInt parseFloat isNaN isFinite encodeURIComponent decodeURIComponent structuredClone atob btoa"),
		methodGroup("Array", "map filter reduce reduceRight forEach find findIndex findLast some every includes push pop shift unshift slice splice concat join sort reverse flat flatMap indexOf lastIndexOf fill length at"),
		methodGroup("Promise", "then catch finally all allSettled race any resolve reject"),
		methodGroup("JSON", "stringify parse"),
		methodGroup("Object", "keys values entries assign freeze create defineProperty fromEntries hasOwn"),
		methodGroup("console", "log error warn info debug table trace assert group time clear"),
		methodGroup("document", "querySelector querySelectorAll getElementById getElementsByClassName getElementsByTagName createElement createTextNode addEventListener removeEventListener"),
		moduleGroup("react vue svelte next node:fs node:path node:http axios lodash zod express"),
		builtinGroup{kind: editor.CompletionSnippet, detail: "TypeScript 片段", doc: "$snippets", names: "afn fn intf"},
	},
	"javascript": {
		keywordGroup("关键字", "async await break case catch class const continue debugger default delete do else export extends false finally for from function if import in instanceof let new null of return super switch this throw true try typeof undefined var void while with yield"),
		typeGroup("内置对象", "Array Object String Number Boolean Promise Map Set WeakMap WeakSet Date RegExp Error Symbol BigInt JSON Math Reflect Proxy console window document globalThis"),
		funcGroup("全局函数", "fetch setTimeout setInterval clearTimeout clearInterval queueMicrotask parseInt parseFloat isNaN isFinite encodeURIComponent decodeURIComponent structuredClone atob btoa"),
		methodGroup("Array", "map filter reduce reduceRight forEach find findIndex findLast some every includes push pop shift unshift slice splice concat join sort reverse flat flatMap indexOf lastIndexOf fill length at"),
		methodGroup("Promise", "then catch finally all allSettled race any resolve reject"),
		methodGroup("JSON", "stringify parse"),
		methodGroup("Object", "keys values entries assign freeze create defineProperty fromEntries hasOwn"),
		methodGroup("console", "log error warn info debug table trace assert group time clear"),
		methodGroup("String", "split slice substring substr replace replaceAll trim trimStart trimEnd toLowerCase toUpperCase includes startsWith endsWith indexOf lastIndexOf padStart padEnd repeat charAt at"),
		methodGroup("document", "querySelector querySelectorAll getElementById getElementsByClassName addEventListener createElement"),
		moduleGroup("react vue svelte next node:fs node:path node:http axios lodash"),
		builtinGroup{kind: editor.CompletionSnippet, detail: "JavaScript 片段", doc: "$snippets", names: "log fn afn"},
	},
	"java": {
		keywordGroup("关键字", "abstract assert boolean break byte case catch char class const continue default do double else enum extends final finally float for goto if implements import instanceof int interface long native new package private protected public return short static strictfp super switch synchronized this throw throws transient try var void volatile while record sealed permits yield"),
		typeGroup("常用类型", "String Integer Long Double Float Boolean Character Byte Short Object List ArrayList LinkedList Map HashMap LinkedHashMap Set HashSet TreeSet Optional Stream StringBuilder StringBuffer Arrays Collections Objects Math System LocalDate LocalDateTime Duration Instant Collectors"),
		methodGroup("String", "length charAt substring indexOf lastIndexOf contains startsWith endsWith equals equalsIgnoreCase compareTo split replace replaceAll trim strip toLowerCase toUpperCase format valueOf join isEmpty isBlank repeat"),
		methodGroup("List / Map", "add addAll get set put putIfAbsent remove contains containsKey containsValue size isEmpty clear keySet values entrySet stream forEach sort"),
		methodGroup("Stream", "filter map flatMap collect reduce forEach findFirst findAny anyMatch allMatch noneMatch sorted distinct limit skip count toList"),
		funcGroup("System", "out err currentTimeMillis nanoTime getenv getProperty exit arraycopy lineSeparator"),
		funcGroup("Math", "abs max min pow sqrt round floor ceil random sin cos tan log exp"),
		funcGroup("Arrays / Collections", "asList sort stream toString equals fill copyOf emptyList singletonList unmodifiableList"),
		moduleGroup("java.util java.io java.nio java.time java.net java.sql java.util.stream java.util.concurrent"),
	},
	"kotlin": {
		keywordGroup("关键字", "abstract actual annotation as break by catch class companion const constructor continue crossinline data do else enum expect external final finally for fun if import in infix init inline inner interface internal is lateinit noinline object open operator out override package private protected public reified return sealed super suspend tailrec this throw try typealias val var vararg when where while"),
		typeGroup("常用类型", "String Int Long Double Float Boolean Char Any Unit Nothing List MutableList Map MutableMap Set MutableSet Array IntArray Pair Triple Sequence Flow"),
		funcGroup("标准函数", "let run with apply also use takeIf takeUnless require check checkNotNull error println print mutableListOf listOf mutableMapOf mapOf mutableSetOf setOf arrayOf intArrayOf emptyList emptyMap"),
		methodGroup("集合", "map filter flatMap forEach fold reduce find any all none count first last sorted sortedBy distinct groupBy associateBy joinToString sum max min isEmpty isNotEmpty contains"),
		methodGroup("String", "length substring indexOf contains startsWith endsWith replace split trim toLowerCase toUpperCase format toInt toIntOrNull padStart padEnd repeat"),
		moduleGroup("kotlin kotlinx.coroutines kotlin.collections kotlin.text kotlin.io kotlin.math java.util"),
	},
	"c": {
		keywordGroup("关键字", "auto break case char const continue default do double else enum extern float for goto if inline int long register restrict return short signed sizeof static struct switch typedef union unsigned void volatile while _Bool _Complex"),
		typeGroup("常用类型", "size_t ptrdiff_t int8_t int16_t int32_t int64_t uint8_t uint16_t uint32_t uint64_t uintptr_t bool FILE time_t"),
		constGroup("常用常量", "NULL true false EOF EXIT_SUCCESS EXIT_FAILURE INT_MAX INT_MIN RAND_MAX"),
		funcGroup("stdio", "printf scanf sprintf snprintf sscanf fopen fclose fread fwrite fgets fputs fgetc fputc fprintf fflush perror remove rename"),
		funcGroup("stdlib", "malloc calloc realloc free exit abort atoi atof strtol strtod rand srand qsort bsearch getenv system abs labs"),
		funcGroup("string", "strlen strcpy strncpy strcat strncat strcmp strncmp strchr strrchr strstr strtok memcpy memmove memset memcmp"),
		funcGroup("math", "sqrt pow abs fabs sin cos tan floor ceil round log exp fmin fmax"),
		moduleGroup("stdio.h stdlib.h string.h math.h stdint.h stdbool.h time.h ctype.h assert.h limits.h errno.h"),
	},
	"cpp": {
		keywordGroup("关键字", "alignas alignof auto bool break case catch char class const consteval constexpr constinit const_cast continue co_await co_return co_yield decltype default delete do double dynamic_cast else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept nullptr operator private protected public register reinterpret_cast requires return short signed sizeof static static_assert static_cast struct switch template this thread_local throw true try typedef typeid typename union unsigned using virtual void volatile wchar_t while"),
		typeGroup("标准类型", "string string_view vector array map unordered_map set unordered_set pair tuple optional variant any shared_ptr unique_ptr weak_ptr function thread mutex size_t int64_t uint64_t int32_t uint32_t"),
		constGroup("常用常量", "nullptr true false std::endl std::npos"),
		funcGroup("STL 算法", "sort stable_sort find find_if count count_if reverse unique min max minmax sum accumulate transform copy fill remove erase lower_bound upper_bound binary_search"),
		funcGroup("std", "make_unique make_shared make_pair make_tuple move forward swap get distance begin end next prev"),
		methodGroup("vector / string", "push_back pop_back emplace_back size empty clear resize reserve at front back begin end insert erase length substr find c_str data"),
		methodGroup("cout / cin", "std::cout std::cin std::cerr std::endl std::getline std::printf std::format"),
		funcGroup("C 库", "printf scanf sprintf snprintf fopen fclose malloc free memcpy memset strlen strcmp strcpy"),
		moduleGroup("iostream vector string map unordered_map set algorithm memory functional utility cstdio cstring cmath"),
	},
	"csharp": {
		keywordGroup("关键字", "abstract as base bool break byte case catch char checked class const continue decimal default delegate do double else enum event explicit extern false finally fixed float for foreach goto if implicit in int interface internal is lock long namespace new null object operator out override params private protected public readonly ref return sbyte sealed short sizeof stackalloc static string struct switch this throw true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while async await var record init with"),
		typeGroup("常用类型", "String Int32 Int64 Double Decimal Boolean Char Object List Dictionary HashSet IEnumerable Task ValueTask Nullable Guid DateTime TimeSpan Exception Action Func"),
		funcGroup("Console", "WriteLine Write ReadLine ReadKey Read Clear"),
		funcGroup("LINQ 扩展", "Where Select SelectMany First FirstOrDefault Single Any All Count OrderBy OrderByDescending ThenBy GroupBy ToList ToArray ToDictionary Sum Min Max Distinct Contains"),
		methodGroup("String", "Length Substring IndexOf LastIndexOf Contains StartsWith EndsWith Replace Split Trim ToLower ToUpper Format Join IsNullOrEmpty IsNullOrWhiteSpace PadLeft PadRight"),
		methodGroup("集合", "Add AddRange Remove RemoveAt Contains Clear Count Sort Find FindAll ForEach"),
		moduleGroup("System System.IO System.Linq System.Text System.Collections.Generic System.Threading.Tasks System.Net.Http"),
	},
	"php": {
		keywordGroup("关键字", "abstract and array as break callable case catch class clone const continue declare default do echo else elseif empty enddeclare endfor endforeach endif endswitch endwhile enum extends final finally fn for foreach function global goto if implements include include_once instanceof insteadof interface isset list match namespace new or print private protected public readonly require require_once return static switch throw trait try unset use var while xor yield"),
		funcGroup("字符串", "strlen strpos stripos str_replace str_ireplace substr strtolower strtoupper trim ltrim rtrim explode implode sprintf printf number_format htmlspecialchars nl2br"),
		funcGroup("数组", "count array_map array_filter array_reduce array_merge array_keys array_values array_push array_pop array_shift array_unshift in_array array_search array_slice sort rsort usort"),
		funcGroup("常用函数", "var_dump print_r json_encode json_decode file_get_contents file_put_contents fopen fclose fgets fwrite preg_match preg_replace md5 sha1 uniqid time date isset empty define"),
		moduleGroup("PDO mysqli curl Gd Image mbstring json"),
	},
	"ruby": {
		keywordGroup("关键字", "BEGIN END alias and begin break case class def defined? do else elsif end ensure false for if in module next nil not or redo rescue retry return self super then true undef unless until when while yield require require_relative attr_accessor attr_reader attr_writer"),
		funcGroup("Kernel", "puts print p inspect require require_relative attr_accessor attr_reader attr_writer raise loop gets rand sleep format sprintf exit"),
		methodGroup("String", "length size upcase downcase capitalize strip chomp chop split include? start_with? end_with? gsub sub index rindex chars bytes reverse"),
		methodGroup("Array / Hash", "each map select reject find reduce inject push pop shift unshift first last sort uniq compact flatten join include? keys values fetch merge empty? length"),
		typeGroup("常用类", "String Integer Float Array Hash Symbol Range Time File IO Regexp Proc Lambda"),
		moduleGroup("Kernel Enumerable FileUtils JSON YAML Net Logger Set"),
	},
	"lua": {
		keywordGroup("关键字", "and break do else elseif end false for function goto if in local nil not or repeat return then true until while"),
		funcGroup("基础函数", "print pairs ipairs tonumber tostring type select assert error pcall xpcall require setmetatable getmetatable rawget rawset rawlen next unpack"),
		methodGroup("string", "format sub gsub find match gmatch rep len lower upper byte char reverse"),
		methodGroup("table", "insert remove concat sort unpack pack move"),
		methodGroup("math", "abs ceil floor max min random randomseed sqrt sin cos tan modf huge pi tointeger type"),
		moduleGroup("string table math io os coroutine utf8 debug package"),
	},
	"shellscript": {
		keywordGroup("关键字", "if then else elif fi for while until do done case esac in function select time coproc"),
		funcGroup("内建命令", "echo printf read cd pwd export unset local readonly declare typeset set shopt source alias unalias eval exec exit return shift trap test true false command type hash ulimit umask wait jobs bg fg kill"),
		funcGroup("常用命令", "ls cat grep sed awk find xargs sort uniq wc head tail cut tr tee cp mv rm mkdir rmdir touch chmod chown ln curl wget tar git make python go node npm"),
		constGroup("特殊变量", "PATH HOME USER PWD OLDPWD SHELL IFS RANDOM SECONDS LINENO BASH_SOURCE FUNCNAME"),
	},
	"powershell": {
		keywordGroup("关键字", "begin break catch class continue data define do dynamicparam else elseif end enum exit filter finally for foreach from function hidden if in param process return static switch throw trap try until using var while"),
		funcGroup("常用 Cmdlet", "Get-ChildItem Get-Content Set-Content Get-Item Get-ItemProperty New-Item Remove-Item Copy-Item Move-Item Get-Process Start-Process Stop-Process Get-Service Start-Service Stop-Service Invoke-WebRequest Invoke-RestMethod Select-Object Where-Object ForEach-Object Sort-Object Group-Object Measure-Object Format-Table Format-List Out-String Write-Host Write-Output Test-Path Join-Path Split-Path Resolve-Path"),
		constGroup("自动变量", "$_ $PSItem $true $false $null $args $input $this $HOME $PWD $PID $Error $LASTEXITCODE $Matches $PSVersionTable"),
	},
	"sql": {
		keywordGroup("关键字", "SELECT FROM WHERE INSERT INTO VALUES UPDATE SET DELETE CREATE ALTER DROP TABLE VIEW INDEX DATABASE SCHEMA JOIN INNER LEFT RIGHT FULL OUTER CROSS ON AS AND OR NOT IN LIKE BETWEEN IS NULL GROUP BY ORDER HAVING LIMIT OFFSET UNION UNION ALL DISTINCT CASE WHEN THEN ELSE END PRIMARY KEY FOREIGN REFERENCES UNIQUE CHECK DEFAULT CONSTRAINT CASCADE EXISTS"),
		funcGroup("聚合函数", "COUNT SUM AVG MIN MAX GROUP_CONCAT STRING_AGG"),
		funcGroup("常用函数", "COALESCE IFNULL NULLIF CAST CONVERT LOWER UPPER LENGTH TRIM LTRIM RTRIM SUBSTR SUBSTRING REPLACE CONCAT CONCAT_WS NOW CURRENT_TIMESTAMP DATE_FORMAT EXTRACT ROUND FLOOR CEIL ABS ROW_NUMBER RANK DENSE_RANK LAG LEAD"),
		typeGroup("数据类型", "INT INTEGER BIGINT SMALLINT DECIMAL NUMERIC FLOAT DOUBLE VARCHAR CHAR TEXT BOOLEAN DATE TIMESTAMP TIME JSON JSONB UUID BLOB"),
	},
	"html": {
		keywordGroup("标签", "div span p a img ul ol li h1 h2 h3 h4 h5 h6 header footer main nav section article aside form input button select option textarea label table thead tbody tr th td script style link meta title html head body canvas video audio iframe pre code strong em br hr"),
		methodGroup("常用属性", "class id style href src alt title type value placeholder disabled checked selected target rel name role data- aria-label onclick onchange"),
		funcGroup("属性值", "text/css text/javascript stylesheet noopener noreferrer _blank button submit checkbox radio email password"),
	},
	"css": {
		keywordGroup("常用属性", "display position color background background-color background-image margin padding border border-radius font-family font-size font-weight line-height width height max-width min-width max-height gap flex flex-direction flex-wrap justify-content align-items align-content grid grid-template-columns grid-template-rows grid-column grid-row overflow z-index opacity box-shadow transform transition animation cursor text-align text-decoration white-space"),
		funcGroup("取值", "flex grid block inline inline-block none absolute relative fixed sticky center space-between space-around column row wrap nowrap auto inherit pointer"),
		funcGroup("常用函数", "var calc rgb rgba hsl hsla linear-gradient radial-gradient url clamp min max repeat minmax translate rotate scale"),
		funcGroup("伪类", "hover focus active visited first-child last-child nth-child before after disabled checked"),
	},
	"markdown": {
		methodGroup("语法", "**粗体** *斜体* ~~删除线~~ `行内代码` - 列表 1. 有序列表 > 引用 --- 分隔线 [链接](url) ![图片](url) ```代码块``` | 表格 |"),
	},
	"json": {
		constGroup("关键字", "true false null"),
	},
	"yaml": {
		constGroup("关键字", "true false null yes no on off"),
	},
	"swift": {
		keywordGroup("关键字", "actor any as associatedtype async await break case catch class continue convenience default defer deinit do else enum extension fallthrough fileprivate final for func get guard if import in init inout internal is let mutating nil nonisolated open operator override private protocol public repeat rethrows return self Self set some static struct subscript super switch throw throws try typealias unowned var weak where while"),
		typeGroup("标准类型", "String Int Double Float Bool Array Dictionary Set Optional Result Void Any AnyObject"),
		funcGroup("标准函数", "print debugPrint dump min max abs stride zip map filter reduce compactMap flatMap sorted reversed enumerated"),
		methodGroup("String", "count isEmpty append insert remove hasPrefix hasSuffix lowercased uppercased split components joined contains replacingOccurrences"),
		methodGroup("Array", "append insert remove removeAll contains first last map filter reduce forEach sorted sort reverse enumerated prefix suffix"),
		moduleGroup("Foundation SwiftUI UIKit Combine Dispatch"),
	},
	"dart": {
		keywordGroup("关键字", "abstract as assert async await break case catch class const continue covariant default deferred do dynamic else enum export extends extension external factory false final finally for get if implements import in interface is late library mixin new null on operator part required rethrow return set show static super switch sync this throw true try typedef var void while with yield"),
		typeGroup("常用类型", "String int double num bool List Map Set Future Stream Iterable Duration DateTime Object dynamic void Null RegExp"),
		methodGroup("String / List", "length isEmpty isNotEmpty substring contains startsWith endsWith replaceAll split trim toLowerCase toUpperCase padLeft padRight add addAll remove where map forEach fold any every contains join sort"),
		funcGroup("全局函数", "print debugPrint identical compareTo parse tryParse max min"),
		moduleGroup("dart:async dart:convert dart:io dart:math dart:collection package:flutter package:http"),
	},
	"zig": {
		keywordGroup("关键字", "addrspace align allowzero and anyframe anytype asm async await break callconv catch comptime const continue defer else enum errdefer error export extern fn for if inline noalias noinline nosuspend opaque or orelse packed pub resume return linksection struct suspend switch test threadlocal try union unreachable usingnamespace var volatile while"),
		constGroup("常量", "true false null undefined"),
		typeGroup("类型", "i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f16 f32 f64 f80 f128 bool void anyerror anyopaque noreturn type"),
		funcGroup("内建函数", "@import @as @intCast @floatCast @ptrCast @alignCast @bitCast @sizeOf @alignOf @offsetOf @typeInfo @TypeOf @compileError @compileLog @panic @trap @memcpy @memset @min @max @intFromFloat @floatFromInt @errorName @field @hasField @hasDecl"),
		moduleGroup("std std.debug std.io std.fs std.mem std.ArrayList std.StringHashMap std.heap std.time std.math std.process"),
	},
	"gdscript": {
		keywordGroup("关键字", "and as assert await break breakpoint class class_name const continue elif else enum extends false for func if in is match not null or pass preload return self signal static super tool true var void while yield"),
		typeGroup("内置类型", "bool int float String StringName Vector2 Vector3 Vector4 Vector2i Vector3i Rect2 Transform2D Transform3D Basis Color Node Node2D Node3D Control Resource PackedScene Array Dictionary Callable Signal Variant"),
		funcGroup("全局函数", "print printt prints printraw push_error push_warning str len range min max abs clamp lerp sign floor ceil round sqrt pow sin cos tan deg_to_rad rad_to_deg randi randf randi_range randf_range typeof is_instance_valid load instantiate"),
		constGroup("常量", "PI TAU INF NAN OK ERR_FAILED"),
		moduleGroup("Input OS Engine Time DisplayServer RenderingServer PhysicsServer2D PhysicsServer3D AudioServer ResourceLoader"),
	},
	"scala": {
		keywordGroup("关键字", "abstract case catch class def do else extends false final finally for forSome if implicit import lazy match new null object override package private protected return sealed super this throw trait true try type val var while with yield given using enum export extension then"),
		funcGroup("标准函数", "println print printf require assert map flatMap filter foldLeft foldRight reduce forall exists find collect sortBy sorted mkString head tail take drop zip count sum"),
		typeGroup("常用类型", "String Int Long Double Float Boolean Char Unit Any Nothing List Seq Vector Map Set Option Some None Either Left Right Future Try Success Failure"),
		moduleGroup("scala scala.collection scala.concurrent scala.util"),
	},
	"elixir": {
		keywordGroup("关键字", "after alias and case catch cond def defdelegate defexception defimpl defmacro defmodule defp defprotocol defstruct do else end fn for if import in not or quote raise receive require rescue reraise try unless unquote while with"),
		funcGroup("常用函数", "IO.puts IO.inspect Enum.map Enum.filter Enum.reduce Enum.each Enum.find Enum.sort Enum.uniq Map.get Map.put Map.keys Map.values String.length String.upcase String.downcase String.split String.trim List.first List.last Kernel.sigil_s"),
		typeGroup("常用类型", "List Map Tuple String Atom Integer Float Struct MapSet Range Fun PID Reference Port"),
		moduleGroup("Enum Map String List IO File GenServer Supervisor Agent Task Logger Mix"),
	},
	"haskell": {
		keywordGroup("关键字", "case class data default deriving do else foreign if import in infix infixl infixr instance let module newtype of then type where as hiding qualified"),
		funcGroup("Prelude", "map filter foldr foldl foldl' fmap (<$>) (>>=) (>>) pure return print putStrLn putStr getLine read show length null head tail take drop zip zipWith concat concatMap reverse elem notElem any all sum product maximum minimum"),
		typeGroup("常用类型", "Int Integer Float Double Bool Char String Maybe Either IO [] () Ordering Read Show Eq Ord Num Functor Applicative Monad"),
		moduleGroup("Prelude Data.List Data.Map Data.Set Data.Maybe Data.Char Control.Monad System.IO Text"),
	},
	"r": {
		keywordGroup("关键字", "if else repeat while function for in next break TRUE FALSE NULL Inf NaN NA NA_integer_ NA_real_ NA_complex_ NA_character_"),
		funcGroup("常用函数", "print cat paste paste0 sprintf seq rep length nrow ncol class str dim names head tail subset summary str c list vector matrix data.frame read.csv write.csv read.table write.table library require install.packages setwd getwd apply lapply sapply vapply mapply tapply mean median sd var min max sum abs round"),
		moduleGroup("base stats utils graphics grDevices methods datasets"),
	},
	"perl": {
		keywordGroup("关键字", "my our local state sub package use require if elsif else unless while until for foreach do last next redo return die warn eval"),
		funcGroup("常用函数", "print printf say sprintf chomp chop length substr index rindex split join push pop shift unshift sort keys values each exists delete defined undef ref open close read write stat die warn"),
		typeGroup("常用变量", "$_ @_ %ENV @ARGV $0 $! $@ $$ %INC"),
		moduleGroup("strict warnings utf8 Data::Dumper File::Spec Getopt::Long JSON::PP LWP::UserAgent DBI"),
	},
}

// builtinLangKey resolves the table key for a tab from its language id,
// UI mode, display name or file extension.
func builtinLangKey(t *tab) string {
	if t == nil {
		return ""
	}
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.NewReplacer(" ", "", "-", "", "_", "", ".", "").Replace(s)
		switch s {
		case "c++", "cpp", "cplusplus":
			return "cpp"
		case "c#", "csharp", "cs":
			return "csharp"
		case "shell", "shellscript", "bash", "sh", "zsh":
			return "shellscript"
		case "typescriptjsx", "tsx", "ts":
			return "typescript"
		case "javascriptjsx", "jsx", "js":
			return "javascript"
		case "powershell":
			return "powershell"
		case "plaintext", "text":
			return ""
		}
		return s
	}
	cands := []string{norm(t.lang)}
	if m := langMeta(t.lang); m != nil {
		cands = append(cands, norm(m.ID), norm(m.UIMode), norm(m.Name))
	}
	if t.path != "" {
		ext := strings.TrimPrefix(filepath.Ext(t.path), ".")
		cands = append(cands, norm(ext))
	}
	for _, c := range cands {
		if g, ok := builtinLangCompletions[c]; ok && len(g) > 0 {
			return c
		}
	}
	return ""
}

// builtinCompletionsFor builds offline completion entries for a tab's
// language. Snippet groups carry their bodies in functionSnippetBodies.
func builtinCompletionsFor(t *tab) []editor.Completion {
	key := builtinLangKey(t)
	groups := builtinLangCompletions[key]
	if len(groups) == 0 {
		return nil
	}
	var out []editor.Completion
	seen := map[string]bool{}
	for _, g := range groups {
		for _, name := range strings.Fields(g.names) {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			c := editor.Completion{
				Label:  name,
				Kind:   g.kind,
				Detail: g.detail,
				Insert: name,
			}
			if g.doc == "$snippets" {
				if body, ok := builtinSnippetBodies[key][name]; ok {
					if sn, err := editor.ParseSnippet(body); err == nil {
						c.Snippet = sn
						c.Insert = ""
					}
				}
			} else if g.kind == editor.CompletionKeyword {
				c.Documentation = "关键字"
			} else if g.detail != "" {
				c.Documentation = g.detail
			}
			out = append(out, c)
		}
	}
	return out
}

// builtinSnippetBodies holds the snippet templates referenced by the
// functionSnippets groups.
var builtinSnippetBodies = map[string]map[string]string{
	"go": {
		"iferr": "if err != nil {\n\treturn ${1:err}\n}",
		"forr":  "for ${1:_, v} := range ${2:collection} {\n\t$0\n}",
		"fori":  "for ${1:i} := 0; ${1:i} < ${2:n}; ${1:i}++ {\n\t$0\n}",
	},
	"python": {
		"def":   "def ${1:name}(${2}) -> ${3:None}:\n\t${0:pass}",
		"main":  "if __name__ == \"__main__\":\n\t${0:main()}",
		"class": "class ${1:Name}:\n\tdef __init__(self${2:, value}) -> None:\n\t\t${0:pass}",
	},
	"rust": {
		"fn":     "fn ${1:name}(${2}) -> ${3:()} {\n\t$0\n}",
		"test":   "#[test]\nfn ${1:test_name}() {\n\t${0:assert_eq!(1, 1);}\n}",
		"struct": "struct ${1:Name} {\n\t${2:field}: ${3:Type},\n}",
	},
	"typescript": {
		"afn":  "const ${1:name} = (${2}) => {\n\t$0\n};",
		"fn":   "function ${1:name}(${2}): ${3:void} {\n\t$0\n}",
		"intf": "interface ${1:Name} {\n\t${0}\n}",
	},
	"javascript": {
		"log": "console.log(${0});",
		"fn":  "function ${1:name}(${2}) {\n\t$0\n}",
		"afn": "const ${1:name} = (${2}) => {\n\t$0\n};",
	},
}
