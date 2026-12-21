package compiler

import (
	"fmt"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/token"
)

func (c *Compiler) finishEntry() error {
	if c.entryKind != KindLibrary && c.entryKind != KindApp {
		return nil
	}
	tok := token.Token{Type: token.Identifier, Literal: c.entryKind, Line: 1, Column: 1, Length: 1}
	if c.unitName == "" || c.unitVersion == "" || c.unitAuthor == "" {
		return c.diag(tok, diag.E0317, fmt.Sprintf("%s entry requires library/app name, version, and author", c.entryKind), "missing metadata")
	}
	if c.entryKind == KindLibrary && len(c.moduleExports) == 0 {
		return c.diag(tok, diag.E0318, "library must export at least one name", "no exports")
	}
	return nil
}

func (c *Compiler) compileLibraryStatement(node *ast.LibraryStatement) error {
	if c.entryKind != KindLibrary {
		return c.diag(node.Token, diag.E0316, "`library` is only legal in lib.boq", "not a library entry")
	}
	if c.unitName != "" {
		return c.diag(node.Token, diag.E0316, "library name already declared", "duplicate library")
	}
	c.unitName = node.Name
	return nil
}

func (c *Compiler) compileAppStatement(node *ast.AppStatement) error {
	if c.entryKind != KindApp {
		return c.diag(node.Token, diag.E0316, "`app` is only legal in app.boq", "not an app entry")
	}
	if c.unitName != "" {
		return c.diag(node.Token, diag.E0316, "app name already declared", "duplicate app")
	}
	c.unitName = node.Name
	return nil
}

func (c *Compiler) compileVersionStatement(node *ast.VersionStatement) error {
	if c.entryKind != KindLibrary && c.entryKind != KindApp {
		return c.diag(node.Token, diag.E0316, "`version` is only legal in lib.boq or app.boq", "not an entry file")
	}
	if c.unitVersion != "" {
		return c.diag(node.Token, diag.E0316, "version already declared", "duplicate version")
	}
	c.unitVersion = node.Value
	return nil
}

func (c *Compiler) compileAuthorStatement(node *ast.AuthorStatement) error {
	if c.entryKind != KindLibrary && c.entryKind != KindApp {
		return c.diag(node.Token, diag.E0316, "`author` is only legal in lib.boq or app.boq", "not an entry file")
	}
	if c.unitAuthor != "" {
		return c.diag(node.Token, diag.E0316, "author already declared", "duplicate author")
	}
	c.unitAuthor = node.Value
	return nil
}
