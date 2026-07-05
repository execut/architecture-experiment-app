package app

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "sort"
    "strings"

    "architecture-bricks/app/registry"
    _ "architecture-bricks/app/v2-scenario-of-transaction/products"
    "architecture-bricks/contract"
)

var DatabaseURL string = "postgres://postgres@localhost:15433/products?sslmode=disable"

func NewApplication(ctx context.Context) (contract.Application, error) {
    return NewApplicationByVariant(ctx, os.Getenv("APP_VARIANT"))
}

func NewApplicationByVariant(ctx context.Context, variant string) (contract.Application, error) {
    variants, err := ApplicationVariants()
    if err != nil {
        return nil, err
    }

    if len(variants) == 0 {
        return nil, fmt.Errorf("application variants not found")
    }

    if variant == "" {
        variant = variants[0]
    }

    if !hasApplicationVariant(variants, variant) {
        return nil, fmt.Errorf("unknown APP_VARIANT %q", variant)
    }

    registry.DatabaseURL = DatabaseURL

    constructor, ok := registry.Constructor(variant)
    if !ok {
        return nil, fmt.Errorf("application constructor for APP_VARIANT %q is not registered", variant)
    }

    return constructor(ctx)
}

func ApplicationVariants() ([]string, error) {
    _, filename, _, ok := runtime.Caller(0)
    if !ok {
        return nil, fmt.Errorf("cannot detect application variants: caller is unknown")
    }

    entries, err := os.ReadDir(filepath.Dir(filename))
    if err != nil {
        return nil, err
    }

    variants := make([]string, 0, len(entries))
    for _, entry := range entries {
        if !entry.IsDir() || entry.Name() == "registry" {
            continue
        }

        variants = append(variants, strings.ReplaceAll(entry.Name(), "-", "_"))
    }

    sort.Strings(variants)

    return variants, nil
}

func hasApplicationVariant(variants []string, variant string) bool {
    for _, applicationVariant := range variants {
        if applicationVariant == variant {
            return true
        }
    }

    return false
}
