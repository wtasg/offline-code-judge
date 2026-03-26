package wrapper

import (
"encoding/json"
"fmt"
"strings"
)

type interfaceSpec struct {
	FunctionName  string     `json:"function_name"`
	InputMode     string     `json:"input_mode"`
	ParserVersion int        `json:"parser_version"`
	Arguments     []argSpec  `json:"arguments"`
	Return        returnSpec `json:"return"`
}

type argSpec struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Line   int    `json:"line"`
	Format string `json:"format,omitempty"`
}

type returnSpec struct {
	Type   string `json:"type"`
	Format string `json:"format,omitempty"`
}

// Generate wraps userCode with a platform harness that reads stdin, calls
// solve(), and prints the result. Returns userCode unchanged when ifaceJSON
// is nil/empty or input_mode is not "platform_wrapper".
func Generate(language, userCode string, ifaceJSON []byte) (string, error) {
	if len(ifaceJSON) == 0 {
		return userCode, nil
	}
	var iface interfaceSpec
	if err := json.Unmarshal(ifaceJSON, &iface); err != nil || iface.InputMode != "platform_wrapper" {
		return userCode, nil
	}
	switch language {
	case "python":
		return generatePython(userCode, iface)
	case "javascript", "typescript_v6":
		return generateJS(userCode, iface)
	case "go":
		return generateGo(userCode, iface)
	default:
		return userCode, nil
	}
}

// ---- Python -----------------------------------------------------------------

func generatePython(userCode string, iface interfaceSpec) (string, error) {
	var b strings.Builder
	b.WriteString("import sys as _sys\n\n")
	b.WriteString("def _main():\n")
	b.WriteString("    _lines = _sys.stdin.read().rstrip('\\n').split('\\n')\n")
	callArgs := []string{}
	for _, arg := range iface.Arguments {
		b.WriteString(fmt.Sprintf("    %s = %s\n", arg.Name, pythonParseExpr(arg)))
		if !strings.HasPrefix(arg.Name, "_") {
			callArgs = append(callArgs, arg.Name)
		}
	}
	fn := iface.FunctionName
	if fn == "" {
		fn = "solve"
	}
	b.WriteString(fmt.Sprintf("    _result = %s(%s)\n", fn, strings.Join(callArgs, ", ")))
	b.WriteString(pythonPrintResult(iface.Return))
	b.WriteString("\n")
	b.WriteString(userCode)
	b.WriteString("\n\n_main()\n")
	return b.String(), nil
}

func pythonParseExpr(arg argSpec) string {
	switch arg.Type {
	case "int":
		return fmt.Sprintf("int(_lines[%d])", arg.Line)
	case "float":
		return fmt.Sprintf("float(_lines[%d])", arg.Line)
	case "bool":
		return fmt.Sprintf("_lines[%d].strip().lower() == 'true'", arg.Line)
	case "string":
		return fmt.Sprintf("_lines[%d]", arg.Line)
	case "int[]":
		return fmt.Sprintf("list(map(int, _lines[%d].split()))", arg.Line)
	case "float[]":
		return fmt.Sprintf("list(map(float, _lines[%d].split()))", arg.Line)
	case "string[]":
		return fmt.Sprintf("_lines[%d].split()", arg.Line)
	default:
		return fmt.Sprintf("_lines[%d]", arg.Line)
	}
}

func pythonPrintResult(ret returnSpec) string {
	switch ret.Type {
	case "int", "float":
		return "    print(_result)\n"
	case "string":
		return "    print(_result)\n"
	case "bool":
		return "    print('true' if _result else 'false')\n"
	case "int[]", "float[]":
		return "    print(' '.join(str(_x) for _x in _result))\n"
	case "string[]":
		return "    print(' '.join(_result))\n"
	default:
		return "    print(_result)\n"
	}
}

// ---- JavaScript / TypeScript ------------------------------------------------

func generateJS(userCode string, iface interfaceSpec) (string, error) {
	var b strings.Builder
	b.WriteString("process.stdin.resume();\n")
	b.WriteString("process.stdin.setEncoding('utf8');\n")
	b.WriteString("let _input = '';\n")
	b.WriteString("process.stdin.on('data', _d => { _input += _d; });\n")
	b.WriteString("process.stdin.on('end', () => {\n")
	b.WriteString("    const _lines = _input.trimEnd().split('\\n');\n")
	callArgs := []string{}
	for _, arg := range iface.Arguments {
		b.WriteString(fmt.Sprintf("    const %s = %s;\n", arg.Name, jsParseExpr(arg)))
		if !strings.HasPrefix(arg.Name, "_") {
			callArgs = append(callArgs, arg.Name)
		}
	}
	fn := iface.FunctionName
	if fn == "" {
		fn = "solve"
	}
	b.WriteString(fmt.Sprintf("    const _result = %s(%s);\n", fn, strings.Join(callArgs, ", ")))
	b.WriteString(jsPrintResult(iface.Return))
	b.WriteString("});\n\n")
	b.WriteString("// ---- user code ----\n")
	b.WriteString(userCode)
	b.WriteString("\n")
	return b.String(), nil
}

func jsParseExpr(arg argSpec) string {
	switch arg.Type {
	case "int":
		return fmt.Sprintf("parseInt(_lines[%d], 10)", arg.Line)
	case "float":
		return fmt.Sprintf("parseFloat(_lines[%d])", arg.Line)
	case "bool":
		return fmt.Sprintf("_lines[%d].trim() === 'true'", arg.Line)
	case "string":
		return fmt.Sprintf("_lines[%d]", arg.Line)
	case "int[]":
		return fmt.Sprintf("_lines[%d].trim().split(/\\s+/).map(Number)", arg.Line)
	case "float[]":
		return fmt.Sprintf("_lines[%d].trim().split(/\\s+/).map(Number)", arg.Line)
	case "string[]":
		return fmt.Sprintf("_lines[%d].trim().split(/\\s+/)", arg.Line)
	default:
		return fmt.Sprintf("_lines[%d]", arg.Line)
	}
}

func jsPrintResult(ret returnSpec) string {
	switch ret.Type {
	case "int", "float":
		return "    process.stdout.write(String(_result) + '\\n');\n"
	case "string":
		return "    process.stdout.write(_result + '\\n');\n"
	case "bool":
		return "    process.stdout.write((_result ? 'true' : 'false') + '\\n');\n"
	case "int[]", "float[]":
		return "    process.stdout.write(_result.join(' ') + '\\n');\n"
	case "string[]":
		return "    process.stdout.write(_result.join(' ') + '\\n');\n"
	default:
		return "    process.stdout.write(String(_result) + '\\n');\n"
	}
}

// ---- Go ---------------------------------------------------------------------

func generateGo(userCode string, iface interfaceSpec) (string, error) {
	var b strings.Builder
	b.WriteString("package main\n\n")
	b.WriteString("import (\n\t\"bufio\"\n\t\"fmt\"\n\t\"math\"\n\t\"os\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\n")
	b.WriteString("var (\n\t_ = math.Abs\n\t_ = sort.Ints\n\t_ = strings.Split\n\t_ = strconv.Itoa\n)\n\n")
	b.WriteString("func main() {\n")
	b.WriteString("\t_sc := bufio.NewScanner(os.Stdin)\n")
	b.WriteString("\t_sc.Buffer(make([]byte, 1<<20), 1<<20)\n")
	b.WriteString("\tvar _lines []string\n")
	b.WriteString("\tfor _sc.Scan() {\n\t\t_lines = append(_lines, _sc.Text())\n\t}\n")
	b.WriteString("\tfor len(_lines) < 32 {\n\t\t_lines = append(_lines, \"\")\n\t}\n")
	callArgs := []string{}
	for _, arg := range iface.Arguments {
		b.WriteString(goParseCode(arg))
		if strings.HasPrefix(arg.Name, "_") {
			b.WriteString(fmt.Sprintf("\t_ = %s\n", arg.Name))
		} else {
			callArgs = append(callArgs, arg.Name)
		}
	}
	fn := iface.FunctionName
	if fn == "" {
		fn = "solve"
	}
	b.WriteString(fmt.Sprintf("\t_result := %s(%s)\n", fn, strings.Join(callArgs, ", ")))
	b.WriteString(goPrintResult(iface.Return))
	b.WriteString("}\n\n")
	b.WriteString("// ---- user code ----\n")
	b.WriteString(userCode)
	b.WriteString("\n")
	return b.String(), nil
}

func goParseCode(arg argSpec) string {
	name := arg.Name
	idx := arg.Line
	switch arg.Type {
	case "int":
		return fmt.Sprintf("\t%s, _ := strconv.Atoi(_lines[%d])\n", name, idx)
	case "float":
		return fmt.Sprintf("\t%s, _ := strconv.ParseFloat(_lines[%d], 64)\n", name, idx)
	case "bool":
		return fmt.Sprintf("\t%s := strings.TrimSpace(_lines[%d]) == \"true\"\n", name, idx)
	case "string":
		return fmt.Sprintf("\t%s := _lines[%d]\n", name, idx)
	case "int[]":
		code := fmt.Sprintf("\t_flds%d := strings.Fields(_lines[%d])\n", idx, idx)
		code += fmt.Sprintf("\t%s := make([]int, len(_flds%d))\n", name, idx)
		code += fmt.Sprintf("\tfor _i, _v := range _flds%d { %s[_i], _ = strconv.Atoi(_v) }\n", idx, name)
		return code
	case "float[]":
		code := fmt.Sprintf("\t_flds%d := strings.Fields(_lines[%d])\n", idx, idx)
		code += fmt.Sprintf("\t%s := make([]float64, len(_flds%d))\n", name, idx)
		code += fmt.Sprintf("\tfor _i, _v := range _flds%d { %s[_i], _ = strconv.ParseFloat(_v, 64) }\n", idx, name)
		return code
	case "string[]":
		return fmt.Sprintf("\t%s := strings.Fields(_lines[%d])\n", name, idx)
	default:
		return fmt.Sprintf("\t%s := _lines[%d]\n", name, idx)
	}
}

func goPrintResult(ret returnSpec) string {
	switch ret.Type {
	case "int", "float":
		return "\tfmt.Println(_result)\n"
	case "string":
		return "\tfmt.Println(_result)\n"
	case "bool":
		return "\tif _result {\n\t\tfmt.Println(\"true\")\n\t} else {\n\t\tfmt.Println(\"false\")\n\t}\n"
	case "int[]":
		return "\t{\n\t\t_s := make([]string, len(_result))\n\t\tfor _i, _v := range _result { _s[_i] = strconv.Itoa(_v) }\n\t\tfmt.Println(strings.Join(_s, \" \"))\n\t}\n"
	case "float[]":
		return "\t{\n\t\t_s := make([]string, len(_result))\n\t\tfor _i, _v := range _result { _s[_i] = strconv.FormatFloat(_v, 'f', -1, 64) }\n\t\tfmt.Println(strings.Join(_s, \" \"))\n\t}\n"
	case "string[]":
		return "\tfmt.Println(strings.Join(_result, \" \"))\n"
	default:
		return "\tfmt.Println(_result)\n"
	}
}
