// ABOUTME: PVX-specific commands and functionality
// ABOUTME: Implements commands for Perl execution

package pvx

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
	"tamarou.com/pvm/internal/cli"
	"tamarou.com/pvm/internal/config"
	"tamarou.com/pvm/internal/log"
	"tamarou.com/pvm/internal/project"
	"tamarou.com/pvm/internal/tool"
	"tamarou.com/pvm/internal/tool/install"
)

// osExit allows for test mocking of os.Exit
var osExit = os.Exit

// NewCommand creates a new PVX command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "pvx [options] script.pl [args...]",
		Short:              "Perl Version eXecutor",
		Long:               "Runs a Perl script or tool with the perl and the modules of the project.\n\nOptions for pvx go before the script or tool. What follows it is passed on.\nOutside a project, or with an isolation option, the environment is isolated.",
		DisableFlagParsing: false,
		DisableAutoGenTag:  true,
		SilenceUsage:       true,
		SilenceErrors:      true,
		Args:               cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			// Get UI instance for styled output
			ui := cli.GetUI(cmd)
			// Get flags
			perlVersion, _ := cmd.Flags().GetString("perl")
			rootDir, _ := cmd.Flags().GetString("root")
			verbose, _ := cmd.Flags().GetBool("verbose")
			quiet, _ := cmd.Flags().GetBool("quiet")
			debug, _ := cmd.Flags().GetBool("debug")
			executeCode, _ := cmd.Flags().GetString("execute")
			executeFeaturesCode, _ := cmd.Flags().GetString("execute-features")
			forceVersion, _ := cmd.Flags().GetBool("force")
			noInstall, _ := cmd.Flags().GetBool("no-install")
			isolated, _ := cmd.Flags().GetBool("isolated")
			isolationDir, _ := cmd.Flags().GetString("isolation-dir")
			isolationLevel, _ := cmd.Flags().GetString("isolation")
			noCleanup, _ := cmd.Flags().GetBool("no-cleanup")
			envName, _ := cmd.Flags().GetString("name")

			// Get filesystem isolation flags
			readOnlyPaths, _ := cmd.Flags().GetStringArray("ro-path")
			readWritePaths, _ := cmd.Flags().GetStringArray("rw-path")
			isolatedOutput, _ := cmd.Flags().GetBool("isolated-output")
			saveOutputDir, _ := cmd.Flags().GetString("save-output-dir")

			// Get environment variable isolation flags
			preserveEnv, _ := cmd.Flags().GetStringArray("preserve-env")
			clearEnv, _ := cmd.Flags().GetStringArray("clear-env")

			// Get module path configuration flags
			includeModulePaths, _ := cmd.Flags().GetStringArray("include-path")
			customModulePath, _ := cmd.Flags().GetString("module-path")
			requiredModules, _ := cmd.Flags().GetStringArray("require")
			autoInstall, _ := cmd.Flags().GetBool("auto-install")
			autoDetectDeps, _ := cmd.Flags().GetBool("auto-detect-deps")
			additionalDeps, _ := cmd.Flags().GetStringArray("with")

			// Check if we're executing code directly or running a script
			// Allow empty code if either -e or -E flags were explicitly provided
			executeCodeProvided := cmd.Flags().Changed("execute")
			executeFeaturesCodeProvided := cmd.Flags().Changed("execute-features")

			if !executeCodeProvided && !executeFeaturesCodeProvided && len(args) == 0 {
				_ = cmd.Help() // Ignoring error as we're exiting anyway
				return
			}

			// Load configuration
			cfg, err := config.LoadEffectiveConfig()
			if err != nil {
				log.Warnf("Failed to load configuration: %v", err)
				// Continue with default values
			}

			// Create execution options with defaults from configuration if available
			options := &ExecutionOptions{
				Args:         args,
				PerlVersion:  perlVersion,
				RootDir:      rootDir,
				Verbose:      verbose,
				Quiet:        quiet,
				Debug:        debug,
				ForceVersion: forceVersion,
				Env:          make(map[string]string),
				Isolated:     isolated,
				IsolationDir: isolationDir,
				NoCleanup:    noCleanup,
				EnvName:      envName,
				Stdin:        cmd.InOrStdin(),
				Stdout:       cmd.OutOrStdout(),
				Stderr:       cmd.ErrOrStderr(),
			}

			// Fill in values from configuration if available and not overridden by command line flags
			if cfg != nil && cfg.PVX != nil {
				// Set default isolation level from config if not specified on command line
				if isolationLevel == "" && !isolated && cfg.PVX.IsolationLevel != "" {
					options.IsolationLevel = IsolationLevel(cfg.PVX.IsolationLevel)
					if options.Verbose {
						log.Infof("Using isolation level '%s' from configuration", options.IsolationLevel)
					}
				}

				// Apply cleanup setting from config if not specified on command line
				if !cmd.Flags().Changed("no-cleanup") {
					options.NoCleanup = !cfg.PVX.CleanupAfter
					if options.Verbose {
						if options.NoCleanup {
							log.Infof("Using 'no-cleanup' setting from configuration")
						} else {
							log.Infof("Using 'cleanup' setting from configuration")
						}
					}
				}

				// Apply filesystem isolation settings from config if not specified on command line
				if len(readOnlyPaths) == 0 && len(cfg.PVX.IsolationReadOnlyPaths) > 0 {
					options.ReadOnlyPaths = cfg.PVX.IsolationReadOnlyPaths
					if options.Verbose {
						log.Infof("Using read-only paths from configuration: %v", options.ReadOnlyPaths)
					}
				} else {
					options.ReadOnlyPaths = readOnlyPaths
				}

				if len(readWritePaths) == 0 && len(cfg.PVX.IsolationReadWritePaths) > 0 {
					options.ReadWritePaths = cfg.PVX.IsolationReadWritePaths
					if options.Verbose {
						log.Infof("Using read-write paths from configuration: %v", options.ReadWritePaths)
					}
				} else {
					options.ReadWritePaths = readWritePaths
				}

				// Apply isolated output settings from config if not specified on command line
				if !cmd.Flags().Changed("isolated-output") {
					options.IsolatedOutput = cfg.PVX.IsolatedOutput
					if options.Verbose && options.IsolatedOutput {
						log.Infof("Using isolated output setting from configuration")
					}
				} else {
					options.IsolatedOutput = isolatedOutput
				}

				// Apply save output directory setting from config if not specified on command line
				if saveOutputDir == "" && cfg.PVX.SaveOutputDir != "" {
					options.SaveOutputDir = cfg.PVX.SaveOutputDir
					if options.Verbose {
						log.Infof("Using save output directory from configuration: %s", options.SaveOutputDir)
					}
				} else {
					options.SaveOutputDir = saveOutputDir
				}

				// Apply environment variable settings from config if not specified on command line
				if len(preserveEnv) == 0 && len(cfg.PVX.PreserveEnvVars) > 0 {
					options.PreserveEnv = cfg.PVX.PreserveEnvVars
					if options.Verbose {
						log.Infof("Using preserved environment variables from configuration: %v", options.PreserveEnv)
					}
				} else {
					options.PreserveEnv = preserveEnv
				}

				// Always apply clearEnv from command line as it's more specific
				options.ClearEnv = clearEnv

				// Apply module path settings from config if not specified on command line
				if len(includeModulePaths) == 0 && len(cfg.PVX.AdditionalModulePaths) > 0 {
					options.AdditionalModulePaths = cfg.PVX.AdditionalModulePaths
					if options.Verbose {
						log.Infof("Using additional module paths from configuration: %v", options.AdditionalModulePaths)
					}
				} else {
					options.AdditionalModulePaths = includeModulePaths
				}

				if customModulePath == "" && cfg.PVX.CustomModulePath != "" {
					options.CustomModulePath = cfg.PVX.CustomModulePath
					if options.Verbose {
						log.Infof("Using custom module path from configuration: %s", options.CustomModulePath)
					}
				} else {
					options.CustomModulePath = customModulePath
				}

				// Set required modules and auto-install flag
				options.RequiredModules = requiredModules
				options.RequiredModules = append(options.RequiredModules, additionalDeps...)
				options.AutoInstallModules = autoInstall
				options.AutoDetectDependencies = autoDetectDeps
			} else {
				// If no config or PVX config, use command line flags directly
				options.ReadOnlyPaths = readOnlyPaths
				options.ReadWritePaths = readWritePaths
				options.IsolatedOutput = isolatedOutput
				options.SaveOutputDir = saveOutputDir
				options.PreserveEnv = preserveEnv
				options.ClearEnv = clearEnv
				options.AdditionalModulePaths = includeModulePaths
				options.CustomModulePath = customModulePath
				options.RequiredModules = requiredModules
				options.RequiredModules = append(options.RequiredModules, additionalDeps...)
				options.AutoInstallModules = autoInstall
				options.AutoDetectDependencies = autoDetectDeps
			}

			// Set isolation level if provided
			if isolationLevel != "" {
				options.IsolationLevel = IsolationLevel(isolationLevel)
				if options.Verbose {
					log.Infof("Using isolation level '%s' from command line", options.IsolationLevel)
				}
			} else if isolated {
				// Backward compatibility: if --isolated flag is used without --isolation,
				// default to local isolation
				options.IsolationLevel = IsolationLocal
				if options.Verbose {
					log.Infof("Using isolation level 'local' due to --isolated flag (legacy mode)")
				}
			}

			// Note: Filesystem isolation features have been removed with the elimination of high isolation level

			// A tool of the project comes first, then one that "pvm tool add"
			// installed. That one runs without the project's modules, which can
			// be built for another perl.
			detector := tool.NewDetector()
			var projectCtx *project.ProjectContext
			if isolationLevel == "" && !isolated && isolationDir == "" && envName == "" {
				projectCtx = currentProject()
			}
			runsCode := executeCodeProvided || executeFeaturesCodeProvided
			switch {
			case !runsCode && projectCtx != nil && hasProgram(filepath.Join(projectCtx.LocalLibDir, "bin"), args[0]):
				detector.AddKnownTool(args[0])
				addProjectPaths(options, projectCtx)
			case !runsCode && useInstalledTool(options, args[0]):
				detector.AddKnownTool(args[0])
			case projectCtx != nil:
				addProjectPaths(options, projectCtx)
			}

			// Handle no-install flag
			if noInstall {
				options.AutoInstallModules = false
			}

			if executeCode != "" || executeFeaturesCode != "" {
				// Determine which code to execute and whether to enable features
				var codeToExecute string
				var enableFeatures bool

				if executeFeaturesCode != "" {
					codeToExecute = executeFeaturesCode
					enableFeatures = true
				} else {
					codeToExecute = executeCode
					enableFeatures = false
				}

				// Execute Perl code directly
				log.Debugf("Executing Perl code: %s (features enabled: %v)", codeToExecute, enableFeatures)
				options.InlineCode = codeToExecute
				options.EnableFeatures = enableFeatures
				_, err = ExecuteInlineCode(options)
			} else {
				// Use the enhanced tool detector to determine execution mode
				detector.SetOptions(false, false) // Strict mode, prefer tool mode for ambiguous cases

				detectionResult, detectionErr := detector.DetectExecutionMode(args)
				if detectionErr != nil {
					// Handle detection errors
					if toolErr, ok := detectionErr.(*tool.ToolError); ok && toolErr.Code == tool.ErrAmbiguousMode {
						log.Errorf("Ambiguous execution mode for '%s': %s", args[0], toolErr.Message)
						if len(toolErr.Suggestions) > 0 {
							log.Infof("Use one of these forms to clarify:")
							for _, suggestion := range toolErr.Suggestions {
								log.Infof("  pvx %s", suggestion)
							}
						}
					} else {
						log.Errorf("Failed to detect execution mode: %v", detectionErr)
					}
					osExit(1)
					return
				}

				if verbose {
					log.Infof("Detected execution mode: %s (confidence: %.1f%%) - %s",
						detectionResult.Mode, detectionResult.Confidence*100, detectionResult.Reason)
				}

				switch detectionResult.Mode {
				case tool.ModeTool:
					log.Debugf("Executing tool: %s", detectionResult.ToolName)
					_, err = ExecuteTool(options, detectionResult.ToolName, detectionResult.Arguments)
				case tool.ModeScript:
					options.ScriptPath = detectionResult.ScriptPath
					options.Args = detectionResult.Arguments
					log.Debugf("Executing Perl script: %s", detectionResult.ScriptPath)
					_, err = ExecuteScript(options)
				case tool.ModeInline:
					log.Debugf("Executing inline code: %s", detectionResult.InlineCode)
					options.InlineCode = detectionResult.InlineCode
					_, err = ExecuteInlineCode(options)
				default:
					log.Errorf("Unknown execution mode: %s", detectionResult.Mode)
					osExit(1)
					return
				}
			}

			// If using isolated output and saveOutputDir is specified, copy generated files
			if options.IsolatedOutput && options.SaveOutputDir != "" && err == nil {
				if options.Verbose {
					ui.Status(fmt.Sprintf("Saving output files to %s", options.SaveOutputDir))
				}
				savedFiles, saveErr := saveOutputFiles(options, options.SaveOutputDir)
				if saveErr != nil {
					ui.Warning("Failed to save output files: %v", saveErr)
				} else if len(savedFiles) > 0 && options.Verbose {
					ui.Success("Saved %d files to %s", len(savedFiles), options.SaveOutputDir)
				}
			} else if options.IsolatedOutput && options.SaveOutputDir == "" && options.Verbose {
				ui.Info("Isolated output is enabled but no save directory was specified. Output files will be discarded after execution.")
			}

			// A command that failed has said why itself
			var exitError *exec.ExitError
			if errors.As(err, &exitError) {
				osExit(exitCodeOf(exitError))
				return
			}

			// Handle execution error
			if err != nil {
				ui.Error("Execution failed: %v", err)
				osExit(1)
			}
		},
	}

	// What follows the script or tool is for that script or tool.
	cmd.Flags().SetInterspersed(false)

	// Add PVX-specific flags
	cmd.Flags().Bool("no-install", false, "Don't install missing modules")
	cmd.Flags().StringP("perl", "p", "", "Use a specific Perl version")
	cmd.Flags().StringP("execute", "e", "", "Execute Perl code directly")
	cmd.Flags().StringP("execute-features", "E", "", "Execute Perl code with all features enabled")
	cmd.Flags().String("root", "", "Set environment root directory")
	cmd.Flags().BoolP("verbose", "v", false, "Show additional output")
	cmd.Flags().BoolP("quiet", "q", false, "Suppress all non-error output")
	cmd.Flags().Bool("debug", false, "Show detailed debug output including version resolution process")
	cmd.Flags().BoolP("force", "f", false, "Force using specified Perl version")
	cmd.Flags().BoolP("isolated", "i", false, "Create an isolated environment for the script (deprecated, use --isolation=local instead)")
	cmd.Flags().String("isolation-dir", "", "Specify the directory to use for isolation (default: auto-generated temp dir)")
	cmd.Flags().String("isolation", "", "Set isolation level: global, local, clean")
	cmd.Flags().Bool("no-cleanup", false, "Keep isolation directory after execution (default: cleanup)")

	// Note: Filesystem isolation flags removed with elimination of high isolation level

	// Environment variable isolation flags
	cmd.Flags().StringArray("preserve-env", []string{}, "Preserve specific environment variables in isolation (can be specified multiple times)")
	cmd.Flags().StringArray("clear-env", []string{}, "Remove specific environment variables from all isolation levels (can be specified multiple times)")

	// Module path configuration flags
	cmd.Flags().StringArray("include-path", []string{}, "Add additional module paths to PERL5LIB (can be specified multiple times)")
	cmd.Flags().String("module-path", "", "Specify a custom module installation path")
	cmd.Flags().StringArray("require", []string{}, "Require specific modules and install if missing (can be specified multiple times)")
	cmd.Flags().BoolP("auto-install", "a", false, "Automatically install required modules using PVI")
	cmd.Flags().Bool("auto-detect-deps", true, "Automatically detect dependencies from use/require statements (default: true)")
	cmd.Flags().StringArray("with", []string{}, "Add additional dependencies beyond auto-detected ones (can be specified multiple times)")

	// Named environment flags
	cmd.Flags().String("name", "", "Create a named persistent isolation environment")

	return cmd
}

// currentProject returns the project the current directory is in, or nil.
func currentProject() *project.ProjectContext {
	ctx, err := project.GetCurrentProject()
	if err != nil || !ctx.IsProject {
		return nil
	}
	return ctx
}

// addProjectPaths lets what pvx runs find the modules and the programs of the
// project.
func addProjectPaths(options *ExecutionOptions, ctx *project.ProjectContext) {
	for _, dir := range []string{
		filepath.Join(ctx.RootDir, "lib"),
		filepath.Join(ctx.LocalLibDir, "lib", "perl5"),
	} {
		if _, err := os.Stat(dir); err == nil {
			options.AdditionalModulePaths = append(options.AdditionalModulePaths, dir)
		}
	}
	options.AdditionalBinPaths = append(options.AdditionalBinPaths, filepath.Join(ctx.LocalLibDir, "bin"))
}

// useInstalledTool sets options up to run a tool that "pvm tool add" installed,
// with its own modules and the perl it was installed for. It returns false if
// there is no such tool.
func useInstalledTool(options *ExecutionOptions, name string) bool {
	if name != filepath.Base(name) {
		return false // a path
	}
	storage, err := install.NewToolStorage()
	if err != nil {
		return false
	}
	installed, err := storage.LoadMetadata(name)
	if err != nil || !hasProgram(installed.BinPath, name) {
		return false
	}
	options.AdditionalModulePaths = append(options.AdditionalModulePaths, installed.LocalLibPath)
	options.AdditionalBinPaths = append(options.AdditionalBinPaths, installed.BinPath)
	if options.PerlVersion == "" {
		options.PerlVersion = installed.PerlVersion
	}
	return true
}

// hasProgram reports whether dir has a program called name, which is not a path.
func hasProgram(dir, name string) bool {
	if name != filepath.Base(name) {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, name))
	return err == nil && !info.IsDir()
}
