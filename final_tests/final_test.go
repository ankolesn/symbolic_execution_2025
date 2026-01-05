package final_tests

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"symbolic-execution-course/internal"
)

func TestAllFunctions(t *testing.T) {
	sources, err := GetAllPackageSources(".")
	if err != nil {
		t.Fatalf("Ошибка чтения файлов: %v", err)
	}

	functions := extractAllFunctionsFromPackage(".")

	totalFuncCount := 0
	for _, funcNames := range functions {
		totalFuncCount += len(funcNames)
	}

	fmt.Printf("Файлов: %d, функций: %d\n\n", len(sources), totalFuncCount)

	for fileName, funcNames := range functions {
		t.Run(fileName, func(t *testing.T) {
			for _, funcName := range funcNames {
				t.Run(funcName, func(t *testing.T) {
					start := time.Now()
					results := internal.AnalysePackage(sources, funcName)
					elapsed := time.Since(start)

					if results == nil {
						t.Errorf("Функция %s: анализ не дал результатов", funcName)
					} else {
						fmt.Printf("%s.%s: %d состояний (%v)\n",
							fileName, funcName, len(results), elapsed)

						uniqueReturns := make(map[string]int)
						for _, state := range results {
							if frame := state.GetCurrentFrame(); frame != nil && frame.ReturnValue != nil {
								retStr := frame.ReturnValue.String()
								uniqueReturns[retStr]++
							}
						}

						if len(uniqueReturns) > 0 {
							fmt.Printf("  Возвращаемые значения: ")
							first := true
							for ret := range uniqueReturns {
								if !first {
									fmt.Print(", ")
								}
								fmt.Printf("%s", ret)
								first = false
							}
							fmt.Println()
						}
					}
				})
			}
		})
	}
}

func GetAllPackageSources(dir string) (map[string]string, error) {
	sources := make(map[string]string)

	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска файлов: %v", err)
	}

	for _, file := range files {
		basename := filepath.Base(file)
		if strings.HasSuffix(basename, "_test.go") {
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения файла %s: %v", file, err)
		}

		sources[basename] = string(content)
	}

	return sources, nil
}

func extractFunctionsFromFile(filename string) []string {
	var functions []string
	src, err := os.ReadFile(filename)
	if err != nil {
		return functions
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, string(src), 0)
	if err != nil {
		return functions
	}

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Recv == nil {
				functions = append(functions, x.Name.Name)
			}
		}
		return true
	})

	return functions
}

func extractAllFunctionsFromPackage(dir string) map[string][]string {
	functions := make(map[string][]string)

	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return functions
	}

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}

		funcs := extractFunctionsFromFile(file)
		if len(funcs) > 0 {
			functions[filepath.Base(file)] = funcs
		}
	}

	return functions
}

func RunAllTests() error {
	sources, err := GetAllPackageSources(".")
	if err != nil {
		return fmt.Errorf("ошибка чтения файлов пакета: %v", err)
	}

	functions := extractAllFunctionsFromPackage(".")

	if len(functions) == 0 {
		return fmt.Errorf("функции не найдены")
	}

	totalFunctions := 0
	successfulAnalyses := 0
	failedAnalyses := 0

	for fileName, funcNames := range functions {
		fmt.Printf("\nФайл: %s (функций: %d)\n", fileName, len(funcNames))

		for _, funcName := range funcNames {
			totalFunctions++

			startTime := time.Now()
			results := internal.AnalysePackage(sources, funcName)
			duration := time.Since(startTime)

			if results == nil {
				fmt.Printf("  %s: ошибка\n", funcName)
				failedAnalyses++
			} else {
				successfulAnalyses++
				fmt.Printf("  %s: %d состояний (%v)\n", funcName, len(results), duration)
			}
		}
	}
	return nil
}
