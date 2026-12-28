package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func validatePythonWrite(path string, data []byte) error {
	if !strings.EqualFold(filepath.Ext(path), ".py") {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", "-I", "-S", "-c",
		"import sys; compile(sys.stdin.buffer.read(), '<candidate>', 'exec')")
	cmd.Stdin = bytes.NewReader(data)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Python write rejected: %w: %s", err, output)
	}
	return nil
}
