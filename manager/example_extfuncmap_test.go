// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager_test

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"text/template"

	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/manager"
)

// ExampleCustomFuncMap demonstrates a minimum [miso-template/manager]
// configuration. It gives custom functions to the renderer of Miso Template,
// which uses [text/template].
//
// It is not comprehensive and does not demonstrate the dependencies, polling,
// and rerendering features available in the manager
func Example_customFuncMap() {
	// The program uses the standard logger. This example does not show the log.
	log.SetOutput(io.Discard)

	// Create a simple function to add to CT
	greet := func(n string) string { return "Hello, " + n + "!" }
	fm := template.FuncMap{"greet": greet}

	// Define a template that uses the new function
	tmpl := `{{greet "World"}}`

	// Make a destination path to write the rendered template to
	dir, err := os.MkdirTemp("", "example")
	if err != nil {
		fmt.Printf("[ERROR] %s\n", err)
		return
	}
	defer func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			fmt.Printf("[ERROR] %s\n", removeErr)
		}
	}()
	outPath := filepath.Join(dir, "tmpl.out")

	// Create a TemplateConfig
	tc1 := config.DefaultTemplateConfig() // Start with the default configuration
	tc1.ExtFuncMap = fm                   // Use the ExtFuncMap to add greet
	tc1.Contents = &tmpl                  // Add the template to the configuration
	tc1.Destination = &outPath            // Set the output destination
	tc1.Finalize()                        // Finalize the template config

	// Create the (miso-template) Config
	cfg := config.DefaultConfig()                // Start with default configuration
	cfg.Once = true                              // Perform a one-shot render
	cfg.Templates = &config.TemplateConfigs{tc1} // Add the template created earlier
	cfg.Finalize()                               // Finalize the miso-template configuration

	// Instantiate a runner with the config and with `dry` == false
	runner, err := manager.NewRunner(cfg, false)
	if err != nil {
		fmt.Printf("[ERROR] %s\n", err.Error())
		return
	}

	go runner.Start() // The runner blocks, so must be started in a goroutine
	defer runner.Stop()

	select {

	// When the runner is successfully done, it will emit a message on DoneCh
	case <-runner.DoneCh:
		break

	// When the runner encounters an error, it will emit an error on ErrCh and
	// then return.
	case err = <-runner.ErrCh:
		fmt.Printf("[ERROR] %s\n", err.Error())
		return
	}

	// Read the rendered template from disk
	text, err := os.ReadFile(outPath) //nolint:gosec // G304: the example made the file.
	if err != nil {
		fmt.Printf("[ERROR] %s\n", err)
		return
	}
	fmt.Println(string(text))

	// Output:
	// Hello, World!
}
