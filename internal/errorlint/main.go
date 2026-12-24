// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type packageErrors struct {
	types   map[string]string
	methods map[string]bool
}

func errorMethod(fn *ast.FuncDecl) (string, bool) {
	if fn.Name.Name != "Error" || fn.Recv == nil || len(fn.Recv.List) != 1 ||
		fn.Type.Params.NumFields() != 0 || fn.Type.Results == nil || fn.Type.Results.NumFields() != 1 {
		return "", false
	}
	result, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
	if !ok || result.Name != "string" {
		return "", false
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	switch value := receiver.(type) {
	case *ast.IndexExpr:
		receiver = value.X
	case *ast.IndexListExpr:
		receiver = value.X
	}
	name, ok := receiver.(*ast.Ident)
	if !ok {
		return "", false
	}

	return name.Name, true
}

func errorSentinel(value ast.Expr) bool {
	call, ok := value.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := selector.X.(*ast.Ident)

	return ok && ((pkg.Name == "errors" && selector.Sel.Name == "New") ||
		(pkg.Name == "fmt" && selector.Sel.Name == "Errorf"))
}

func catalogFile(file string) bool {
	name := filepath.Base(file)

	return name == "errors.go" || strings.HasPrefix(name, "errors_")
}

func check(root string) ([]string, error) {
	packages := map[string]*packageErrors{}
	problems := []string{}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if file != root {
				name := entry.Name()
				if strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(file, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}

			return nil
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(tree) {
			return nil
		}
		key := filepath.Dir(file) + ":" + tree.Name.Name
		pkg := packages[key]
		if pkg == nil {
			pkg = &packageErrors{types: map[string]string{}, methods: map[string]bool{}}
			packages[key] = pkg
		}
		for _, declaration := range tree.Decls {
			switch node := declaration.(type) {
			case *ast.FuncDecl:
				if name, ok := errorMethod(node); ok {
					pkg.methods[name] = true
				}
			case *ast.GenDecl:
				for _, spec := range node.Specs {
					switch value := spec.(type) {
					case *ast.TypeSpec:
						pkg.types[value.Name.Name] = file
					case *ast.ValueSpec:
						if node.Tok != token.VAR || len(value.Names) != len(value.Values) || catalogFile(file) {
							continue
						}
						for i, name := range value.Names {
							if strings.HasPrefix(name.Name, "Err") && errorSentinel(value.Values[i]) {
								problems = append(problems, fmt.Sprintf("%s: %s belongs in errors.go", file, name.Name))
							}
						}
					}
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, pkg := range packages {
		for name := range pkg.methods {
			if file, ok := pkg.types[name]; ok && !catalogFile(file) {
				problems = append(problems, fmt.Sprintf("%s: %s belongs in errors.go", file, name))
			}
		}
	}
	sort.Strings(problems)

	return problems, nil
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	problems, err := check(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, problem)
	}
	if len(problems) != 0 {
		os.Exit(1)
	}
}
