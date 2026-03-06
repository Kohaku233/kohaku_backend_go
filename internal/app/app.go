package app

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Kohaku233/kohaku_backend_go/internal/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/database"
	apihttp "github.com/Kohaku233/kohaku_backend_go/internal/http"
	"github.com/Kohaku233/kohaku_backend_go/internal/service"
)

func Run(args []string) error {
	cfg := config.Load()

	db, err := database.Open(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	postService := service.NewPostService(db)
	importService := service.NewImportService(postService)

	if len(args) > 0 {
		switch args[0] {
		case "import":
			return runImportCommand(args[1:], importService)
		case "serve":
			args = args[1:]
		}
	}

	if cfg.AdminToken == config.DefaultAdminToken {
		log.Printf("warning: ADMIN_TOKEN is using the default value %q, please change it before production use", config.DefaultAdminToken)
	}

	router := apihttp.NewRouter(cfg, postService, importService)
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("blog backend is listening on %s", addr)
	return router.Run(addr)
}

func runImportCommand(args []string, importer *service.ImportService) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	dir := fs.String("dir", "./examples/content", "the directory that contains markdown posts")
	defaultStatus := fs.String("default-status", "published", "default post status when front matter does not provide one")
	if err := fs.Parse(args); err != nil {
		return err
	}

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		return fmt.Errorf("resolve import dir: %w", err)
	}

	result, err := importer.ImportDirectory(context.Background(), absDir, *defaultStatus)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "import completed: total=%d created=%d updated=%d skipped=%d\n", result.Imported, result.Created, result.Updated, result.Skipped)
	for _, item := range result.Files {
		fmt.Fprintf(os.Stdout, "- [%s] %s (%s)\n", item.Action, item.Path, item.Slug)
	}

	return nil
}
