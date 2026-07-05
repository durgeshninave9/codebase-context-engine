package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/thinkbattleground/cce/core"
	"github.com/thinkbattleground/cce/core/parser/loader"
	"github.com/thinkbattleground/cce/core/parser/registry"
	"github.com/thinkbattleground/cce/core/storage/sqlite"
	"github.com/thinkbattleground/cce/shared/logger"
)

func printUsage() {
	fmt.Println("Codebase Context Engine (CCE) CLI")
	fmt.Println("Usage:")
	fmt.Println("  cce index <path/to/repository>")
	fmt.Println("  cce search <symbol_name>")
	fmt.Println("  cce callers <symbol_name>")
	fmt.Println("  cce callees <symbol_name>")
	fmt.Println("  cce context <symbol_name>")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 3 {
		printUsage()
	}

	command := os.Args[1]
	argument := os.Args[2]

	// Init basic slog logger (text format for CLI)
	logger.Setup(logger.Config{Level: "info", Format: "text"})

	ctx := context.Background()

	// Default to a local sqlite database file
	dbPath := "cce.db"
	store, err := sqlite.NewSQLiteStorage(dbPath)
	if err != nil {
		slog.Error("failed to open sqlite database", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	// Initialize tables
	err = store.Initialize(ctx)
	if err != nil {
		slog.Error("failed to initialize sqlite tables", "error", err)
		os.Exit(1)
	}

	// Default parser plugin address and registry setup
	pluginAddr := "localhost:50052"
	reg := registry.NewParserRegistry()
	err = loader.ConnectAndRegister(pluginAddr, []string{".go"}, reg)
	if err != nil {
		slog.Warn("could not connect and register go parser plugin (will mock response during processing)", "error", err)
	}

	engine := core.NewEngine(store, reg)

	switch command {
	case "index":
		slog.Info("indexing repository", "path", argument)
		err := engine.IndexRepository(ctx, argument)
		if err != nil {
			slog.Error("indexing failed", "error", err)
			os.Exit(1)
		}
		fmt.Println("Repository indexing completed successfully.")

	case "search":
		slog.Info("searching symbols", "query", argument)
		results, err := engine.Search(ctx, argument)
		if err != nil {
			slog.Error("search failed", "error", err)
			os.Exit(1)
		}

		fmt.Printf("Search Results (%d matches):\n", len(results))
		for _, sym := range results {
			fmt.Printf("  - [%v] %s (%s)\n", sym.Kind, sym.FullyQualifiedName, sym.Location.FilePath)
		}

	case "callers":
		slog.Info("finding callers for symbol", "symbol", argument)
		results, err := engine.Callers(ctx, argument)
		if err != nil {
			slog.Error("failed to find callers", "error", err)
			os.Exit(1)
		}

		fmt.Printf("Callers of '%s' (%d found):\n", argument, len(results))
		for _, sym := range results {
			fmt.Printf("  - %s (%s)\n", sym.FullyQualifiedName, sym.Location.FilePath)
		}

	case "callees":
		slog.Info("finding callees for symbol", "symbol", argument)
		results, err := engine.Callees(ctx, argument)
		if err != nil {
			slog.Error("failed to find callees", "error", err)
			os.Exit(1)
		}

		fmt.Printf("Callees of '%s' (%d found):\n", argument, len(results))
		for _, sym := range results {
			fmt.Printf("  - %s (%s)\n", sym.FullyQualifiedName, sym.Location.FilePath)
		}

	case "context":
		slog.Info("compiling context package", "symbol", argument)
		c, err := engine.Context(ctx, argument)
		if err != nil {
			slog.Error("failed to compile context package", "error", err)
			os.Exit(1)
		}

		fmt.Printf("--- Symbol Context: %s ---\n", c.TargetSymbol.FullyQualifiedName)
		fmt.Printf("Signature: %s\n", c.TargetSymbol.Signature)
		fmt.Printf("File: %s\n", c.TargetSymbol.Location.FilePath)
		fmt.Printf("Docstring: %s\n", c.TargetSymbol.Documentation)
		fmt.Println("\nCode Snippet:")
		if c.TargetSymbol.Properties != nil {
			if snippet, ok := c.TargetSymbol.Properties["code_snippet"]; ok {
				fmt.Println(snippet)
			} else {
				fmt.Println("  [No Code Snippet Available]")
			}
		} else {
			fmt.Println("  [No Code Snippet Available]")
		}

		fmt.Printf("\nCallers (%d):\n", len(c.Callers))
		for _, sym := range c.Callers {
			fmt.Printf("  <- %s\n", sym.FullyQualifiedName)
		}

		fmt.Printf("\nCallees (%d):\n", len(c.Callees))
		for _, sym := range c.Callees {
			fmt.Printf("  -> %s\n", sym.FullyQualifiedName)
		}

	default:
		printUsage()
	}
}
