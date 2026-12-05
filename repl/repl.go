package repl

import (
	"asteroid/evaluator"
	"asteroid/lexer"
	"asteroid/object"
	"asteroid/parser"
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

const PROMPT = ">> "

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	// one environment for the whole session, so bindings carry across lines
	env := object.NewEnvironment()
	env.SetOutput(out)

	// Gracefully handle the exit of the REPL
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("Exiting REPL, Goodbye!")
		os.Exit(0)
	}()

	for {
		fmt.Fprint(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()

		if line == "exit" {
			// send a signal to the channel to exit the REPL
			sigChan <- os.Interrupt
			continue
		}

		p := parser.New(lexer.New(line))
		program := p.ParseProgram()
		if errs := p.Errors(); len(errs) > 0 {
			for _, msg := range errs {
				fmt.Fprintf(out, "\tparse error: %s\n", msg)
			}
			continue
		}

		if evaluated := evaluator.Eval(program, env); evaluated != nil {
			fmt.Fprintln(out, evaluated.Inspect())
		}
	}
}
