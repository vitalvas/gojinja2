package gojinja2

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sync"
)

type Environment struct {
	mu         sync.RWMutex
	loader     TemplateLoader
	filters    map[string]FilterFunc
	tests      map[string]TestFunc
	delimiters Delimiters
}

type Template struct {
	name       string
	source     string
	env        *Environment
	mu         sync.Mutex
	delimiters Delimiters
	ast        *ASTTemplate // cached parse result, compiled lazily on first Render
}

type TemplateLoader interface {
	Load(name string) (string, error)
}

type FileSystemLoader struct {
	searchPath string
}

func NewFileSystemLoader(searchPath string) *FileSystemLoader {
	return &FileSystemLoader{
		searchPath: searchPath,
	}
}

func (l *FileSystemLoader) Load(name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("invalid template name %q", name)
	}
	root, err := os.OpenRoot(filepath.Clean(l.searchPath))
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := root.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

type StringLoader struct {
	templates map[string]string
}

func NewStringLoader(templates map[string]string) *StringLoader {
	return &StringLoader{
		templates: templates,
	}
}

func (l *StringLoader) Load(name string) (string, error) {
	if tmpl, ok := l.templates[name]; ok {
		return tmpl, nil
	}
	return "", fmt.Errorf("template not found: %s", name)
}

func NewEnvironment(loader TemplateLoader) *Environment {
	return &Environment{
		loader:     loader,
		filters:    make(map[string]FilterFunc),
		tests:      make(map[string]TestFunc),
		delimiters: defaultDelimiters,
	}
}

func (e *Environment) SetBlockDelimiters(start, end string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.delimiters.BlockStart = start
	e.delimiters.BlockEnd = end
}

func (e *Environment) SetVariableDelimiters(start, end string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.delimiters.VariableStart = start
	e.delimiters.VariableEnd = end
}

func (e *Environment) SetCommentDelimiters(start, end string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.delimiters.CommentStart = start
	e.delimiters.CommentEnd = end
}

func (e *Environment) AddFilter(name string, fn FilterFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.filters[name] = fn
}

func (e *Environment) AddTest(name string, fn TestFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.tests[name] = fn
}

func (e *Environment) GetTemplate(name string) (*Template, error) {
	if e.loader == nil {
		return nil, fmt.Errorf("no loader configured")
	}

	source, err := e.loader.Load(name)
	if err != nil {
		return nil, err
	}

	return &Template{
		name:   name,
		source: source,
		env:    e,
	}, nil
}

func (e *Environment) FromString(source string) (*Template, error) {
	return &Template{
		name:   "<string>",
		source: source,
		env:    e,
	}, nil
}

func (t *Template) Render(context map[string]any) (string, error) {
	eval := t.env.evaluator()
	ast, err := t.compile(eval.delimiters)
	if err != nil {
		return "", err
	}
	eval.SetContext(maps.Clone(context))

	result, err := eval.Eval(ast)
	if err != nil {
		return "", fmt.Errorf("evaluation error in %s: %w", t.name, err)
	}

	return result, nil
}

func (e *Environment) evaluator() *Evaluator {
	e.mu.RLock()
	defer e.mu.RUnlock()
	eval := NewEvaluator(e.loader)
	eval.delimiters = e.delimiters
	for name, fn := range e.filters {
		eval.AddFilter(name, fn)
	}
	for name, fn := range e.tests {
		eval.AddTest(name, fn)
	}
	return eval
}

func (t *Template) compile(d Delimiters) (*ASTTemplate, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.ast != nil && t.delimiters == d {
		return t.ast, nil
	}
	ast, err := parseTemplate(t.name, t.source, d)
	if err == nil {
		t.ast, t.delimiters = ast, d
	}
	return ast, err
}

func parseTemplate(name, source string, d Delimiters) (*ASTTemplate, error) {
	lex := NewLexer(source)
	lex.SetDelimiters(d)
	tokens, err := lex.Tokenize()
	if err != nil {
		return nil, fmt.Errorf("lexer error in %s: %w", name, err)
	}

	ast, err := NewParser(tokens).Parse()
	if err != nil {
		return nil, fmt.Errorf("parser error in %s: %w", name, err)
	}

	return ast, nil
}

func RenderString(source string, context map[string]any) (string, error) {
	env := NewEnvironment(nil)
	tmpl, err := env.FromString(source)
	if err != nil {
		return "", err
	}
	return tmpl.Render(context)
}
