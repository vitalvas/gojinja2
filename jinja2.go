package gojinja2

import (
	"fmt"
	"os"
	"path/filepath"
)

type Environment struct {
	loader              TemplateLoader
	autoEscape          bool
	filters             map[string]FilterFunc
	tests               map[string]TestFunc
	blockStartString    string
	blockEndString      string
	variableStartString string
	variableEndString   string
	commentStartString  string
	commentEndString    string
}

type Template struct {
	name   string
	source string
	env    *Environment
	ast    *ASTTemplate // cached parse result, compiled lazily on first Render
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
	path := filepath.Join(l.searchPath, name)
	data, err := os.ReadFile(path)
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
		loader:              loader,
		autoEscape:          false,
		filters:             make(map[string]FilterFunc),
		tests:               make(map[string]TestFunc),
		blockStartString:    "{%",
		blockEndString:      "%}",
		variableStartString: "{{",
		variableEndString:   "}}",
		commentStartString:  "{#",
		commentEndString:    "#}",
	}
}

func (e *Environment) SetBlockDelimiters(start, end string) {
	e.blockStartString = start
	e.blockEndString = end
}

func (e *Environment) SetVariableDelimiters(start, end string) {
	e.variableStartString = start
	e.variableEndString = end
}

func (e *Environment) SetCommentDelimiters(start, end string) {
	e.commentStartString = start
	e.commentEndString = end
}

func (e *Environment) AddFilter(name string, fn FilterFunc) {
	e.filters[name] = fn
}

func (e *Environment) AddTest(name string, fn TestFunc) {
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

func (t *Template) Render(context map[string]interface{}) (string, error) {
	ast, err := t.compile()
	if err != nil {
		return "", err
	}

	eval := NewEvaluator(t.env.loader)
	eval.SetContext(context)

	for name, fn := range t.env.filters {
		eval.AddFilter(name, fn)
	}
	for name, fn := range t.env.tests {
		eval.AddTest(name, fn)
	}

	result, err := eval.Eval(ast)
	if err != nil {
		return "", fmt.Errorf("evaluation error in %s: %w", t.name, err)
	}

	return result, nil
}

// compile lexes and parses the template source once, caching the resulting AST
// so repeated Render calls skip both phases.
func (t *Template) compile() (*ASTTemplate, error) {
	if t.ast != nil {
		return t.ast, nil
	}

	lex := NewLexer(t.source)
	lex.SetDelimiters(Delimiters{
		BlockStart:    t.env.blockStartString,
		BlockEnd:      t.env.blockEndString,
		VariableStart: t.env.variableStartString,
		VariableEnd:   t.env.variableEndString,
		CommentStart:  t.env.commentStartString,
		CommentEnd:    t.env.commentEndString,
	})
	tokens, err := lex.Tokenize()
	if err != nil {
		return nil, fmt.Errorf("lexer error in %s: %w", t.name, err)
	}

	ast, err := NewParser(tokens).Parse()
	if err != nil {
		return nil, fmt.Errorf("parser error in %s: %w", t.name, err)
	}

	t.ast = ast
	return ast, nil
}

func RenderString(source string, context map[string]interface{}) (string, error) {
	env := NewEnvironment(nil)
	tmpl, err := env.FromString(source)
	if err != nil {
		return "", err
	}
	return tmpl.Render(context)
}
