package highlight

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

var (
	goKeywords = set("break", "case", "chan", "const", "continue", "default", "defer",
		"else", "fallthrough", "for", "func", "go", "goto", "if", "import",
		"interface", "map", "package", "range", "return", "select", "struct",
		"switch", "type", "var")
	goTypes = set("any", "bool", "byte", "complex64", "complex128", "error",
		"float32", "float64", "int", "int8", "int16", "int32", "int64", "rune",
		"string", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr")
	goBuiltins = set("append", "cap", "clear", "close", "complex", "copy", "delete",
		"imag", "len", "make", "max", "min", "new", "panic", "print", "println",
		"real", "recover")
	goLiterals = set("true", "false", "nil", "iota")

	jsKeywords = set("async", "await", "break", "case", "catch", "class", "const",
		"continue", "debugger", "default", "delete", "do", "else", "export",
		"extends", "finally", "for", "from", "function", "get", "if", "import",
		"in", "instanceof", "let", "new", "of", "return", "set", "static",
		"super", "switch", "this", "throw", "try", "typeof", "var", "void",
		"while", "with", "yield")
	jsTypes = set("Array", "Boolean", "Date", "Error", "JSON", "Map", "Math",
		"Number", "Object", "Promise", "Proxy", "Reflect", "RegExp", "Set",
		"String", "Symbol", "WeakMap", "WeakSet", "bigint", "boolean", "number",
		"object", "string", "symbol", "unknown", "any", "never", "void")
	jsBuiltins = set("console", "document", "window", "globalThis", "module",
		"exports", "require", "process", "fetch", "setTimeout", "clearTimeout",
		"setInterval", "clearInterval", "parseInt", "parseFloat", "isNaN",
		"structuredClone")
	jsLiterals = set("true", "false", "null", "undefined", "NaN", "Infinity")

	tsKeywords = set("abstract", "as", "asserts", "declare", "enum", "implements",
		"infer", "interface", "is", "keyof", "namespace", "readonly", "satisfies",
		"type", "unique")
	tsTypes = set("Awaited", "Partial", "Pick", "Omit", "Record", "Exclude",
		"Extract", "ReturnType", "Parameters", "NonNullable", "Readonly")

	pyKeywords = set("False", "None", "True", "and", "as", "assert", "async",
		"await", "break", "class", "continue", "def", "del", "elif", "else",
		"except", "finally", "for", "from", "global", "if", "import", "in",
		"is", "lambda", "nonlocal", "not", "or", "pass", "raise", "return",
		"try", "while", "with", "yield", "match", "case")
	pyTypes = set("bool", "bytes", "complex", "dict", "float", "frozenset",
		"int", "list", "object", "set", "str", "tuple", "type")
	pyBuiltins = set("abs", "all", "any", "ascii", "bin", "breakpoint",
		"bytearray", "callable", "chr", "classmethod", "compile", "dir", "divmod",
		"enumerate", "eval", "exec", "filter", "format", "getattr", "globals",
		"hasattr", "hash", "help", "hex", "id", "input", "isinstance",
		"issubclass", "iter", "len", "locals", "map", "max", "memoryview", "min",
		"next", "oct", "open", "ord", "pow", "print", "property", "range", "repr",
		"reversed", "round", "setattr", "slice", "sorted", "staticmethod", "sum",
		"super", "vars", "zip")
	pyLiterals = set("True", "False", "None")

	shellKeywords = set("if", "then", "else", "elif", "fi", "for", "while",
		"until", "do", "done", "case", "esac", "function", "in", "select",
		"time", "coproc")
	shellBuiltins = set("alias", "bg", "bind", "break", "builtin", "caller",
		"cd", "command", "compgen", "complete", "compopt", "continue", "declare",
		"dirs", "disown", "echo", "enable", "eval", "exec", "exit", "export",
		"false", "fc", "fg", "getopts", "hash", "help", "history", "jobs",
		"kill", "let", "local", "logout", "mapfile", "popd", "printf", "pushd",
		"pwd", "read", "readarray", "readonly", "return", "set", "shift",
		"shopt", "source", "suspend", "test", "times", "trap", "true", "type",
		"typeset", "ulimit", "umask", "unalias", "unset", "wait")
	shellLiterals = set("true", "false")

	sqlKeywords = set("select", "from", "where", "insert", "into", "values",
		"update", "set", "delete", "create", "table", "drop", "alter", "add",
		"column", "join", "left", "right", "inner", "outer", "full", "cross",
		"on", "group", "by", "order", "having", "limit", "offset", "distinct",
		"as", "and", "or", "not", "is", "in", "like", "between", "union", "all",
		"case", "when", "then", "else", "end", "primary", "key", "foreign",
		"references", "index", "view", "database", "if", "exists", "default",
		"unique", "check", "constraint", "procedure", "function", "trigger",
		"begin", "commit", "rollback", "grant", "revoke", "with", "recursive",
		"asc", "desc", "nulls", "first", "last")
	sqlTypes = set("int", "integer", "smallint", "bigint", "varchar", "char",
		"text", "date", "datetime", "timestamp", "time", "boolean", "bool",
		"decimal", "numeric", "float", "double", "real", "blob", "json", "jsonb",
		"uuid", "serial")
	sqlLiterals = set("true", "false", "null")

	cKeywords = set("auto", "break", "case", "const", "continue", "default", "do",
		"else", "enum", "extern", "for", "goto", "if", "inline", "register",
		"restrict", "return", "sizeof", "static", "struct", "switch", "typedef",
		"union", "volatile", "while", "class", "namespace", "template",
		"typename", "public", "private", "protected", "virtual", "override",
		"final", "new", "delete", "this", "using", "try", "catch", "throw",
		"constexpr", "decltype", "nullptr", "static_cast", "dynamic_cast",
		"reinterpret_cast", "const_cast", "operator", "friend", "explicit",
		"mutable", "noexcept", "_Alignas", "_Alignof", "_Atomic", "_Bool",
		"_Complex", "_Generic", "_Noreturn", "_Static_assert", "_Thread_local")
	cTypes = set("char", "double", "float", "int", "long", "short", "signed",
		"unsigned", "void", "size_t", "ssize_t", "ptrdiff_t", "int8_t", "int16_t",
		"int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t",
		"bool")
	cBuiltins = set("printf", "fprintf", "sprintf", "snprintf", "malloc",
		"calloc", "realloc", "free", "memcpy", "memset", "strlen", "strcmp",
		"strcpy", "fopen", "fclose", "fread", "fwrite", "exit")
	cLiterals = set("true", "false", "NULL")

	rustKeywords = set("as", "async", "await", "break", "const", "continue",
		"crate", "dyn", "else", "enum", "extern", "fn", "for", "if", "impl", "in",
		"let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return",
		"self", "Self", "static", "struct", "super", "trait", "type", "unsafe",
		"use", "where", "while")
	rustTypes = set("i8", "i16", "i32", "i64", "i128", "isize", "u8", "u16",
		"u32", "u64", "u128", "usize", "f32", "f64", "bool", "char", "str",
		"String", "Vec", "Option", "Result", "Box", "Rc", "Arc", "RefCell",
		"Cell", "HashMap", "HashSet", "BTreeMap", "BTreeSet", "Cow")
	rustBuiltins = set("println", "print", "eprintln", "eprint", "format", "vec",
		"panic", "assert", "assert_eq", "assert_ne", "dbg", "todo",
		"unimplemented", "unreachable", "matches", "write", "writeln")
	rustLiterals = set("true", "false", "None", "Some", "Ok", "Err")

	javaKeywords = set("abstract", "assert", "break", "case", "catch", "class",
		"const", "continue", "default", "do", "else", "enum", "extends", "final",
		"finally", "for", "goto", "if", "implements", "import", "instanceof",
		"interface", "native", "new", "package", "private", "protected", "public",
		"return", "static", "strictfp", "super", "switch", "synchronized", "this",
		"throw", "throws", "transient", "try", "volatile", "while", "var",
		"record", "sealed", "permits", "yield")
	javaTypes = set("boolean", "byte", "char", "double", "float", "int", "long",
		"short", "void", "String", "Object", "Integer", "Long", "Double", "Float",
		"Boolean", "Byte", "Short", "Character", "List", "Map", "Set",
		"ArrayList", "HashMap", "HashSet", "Optional", "Stream")
	javaBuiltins = set("System", "Math", "println", "print", "printf", "equals",
		"toString", "valueOf", "parseInt", "length")
	javaLiterals = set("true", "false", "null")
)

func merge(base map[string]bool, words ...string) map[string]bool {
	out := make(map[string]bool, len(base)+len(words))
	for k := range base {
		out[k] = true
	}
	for _, w := range words {
		out[w] = true
	}
	return out
}
