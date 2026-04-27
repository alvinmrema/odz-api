package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"go.uber.org/zap"

	"github.com/alvinmrema/odz-api/internal/config"
)

type application struct {
	config          config.Config
	logger          *zap.SugaredLogger
	handler         http.Handler
	backgroundTasks []func(context.Context)
	// models data.Models
	// mailer mailer.Mailer
	wg sync.WaitGroup
}

func (app *application) serve() error {
	if app.handler == nil {
		return fmt.Errorf("server handler is not configured")
	}

	backgroundCtx, cancelBackgroundTasks := context.WithCancel(context.Background())
	defer cancelBackgroundTasks()
	for _, task := range app.backgroundTasks {
		app.wg.Add(1)
		go func(task func(context.Context)) {
			defer app.wg.Done()
			task(backgroundCtx)
		}(task)
	}

	// Declare a HTTP server using the same settings as in our main() function.
	// Declare a HTTP server with some sensible timeout settings, which listens on the
	// port provided in the config struct and uses the servemux we created above as the
	// handler.
	srv := &http.Server{
		Addr:         app.config.ServerAddress(),
		Handler:      app.handler,
		IdleTimeout:  app.config.Server.IdleTimeout,
		ReadTimeout:  app.config.Server.ReadTimeout,
		WriteTimeout: app.config.Server.WriteTimeout,
	}

	// Create a shutdownError channel. We will use this to receive any errors returned
	// by the graceful Shutdown() function.
	shutdownError := make(chan error)

	// Start a background goroutine.
	go func() {
		// Create a quit channel which carries os.Signal values.
		quit := make(chan os.Signal, 1)

		// Use signal.Notify() to listen for incoming SIGINT and SIGTERM signals and
		// relay them to the quit channel. Any other signals will not be caught by
		// signal.Notify() and will retain their default behavior.
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		// Read the signal from the quit channel. This code will block until a signal is
		// received.
		s := <-quit

		// Log a message to say that the signal has been caught. Notice that we also
		// call the String() method on the signal to get the signal name and include it
		// in the log entry properties.
		// Update the log entry to say "shutting down server" instead of "caught signal".
		// app.logger.PrintInfo("shutting down server", map[string]string{
		// 	"signal": s.String(),
		// })
		app.logger.Infow("caught signal", "signal", s.String())

		// Create a context with a 5-second timeout.
		ctx, cancel := context.WithTimeout(context.Background(), app.config.Server.ShutdownGracePeriod)
		defer cancel()

		// // Call Shutdown() on our server, passing in the context we just made.
		// // Shutdown() will return nil if the graceful shutdown was successful, or an
		// // error (which may happen because of a problem closing the listeners, or
		// // because the shutdown didn't complete before the 5-second context deadline is
		// // hit). We relay this return value to the shutdownError channel.
		// shutdownError <- srv.Shutdown(ctx)

		// Call Shutdown() on the server like before, but now we only send on the
		// shutdownError channel if it returns an error.
		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		cancelBackgroundTasks()

		// Log a message to say that we're waiting for any background goroutines to
		// complete their tasks.
		app.logger.Infow("completing background tasks", "addr", srv.Addr)

		// Call Wait() to block until our WaitGroup counter is zero --- essentially
		// blocking until the background goroutines have finished. Then we return nil on
		// the shutdownError channel, to indicate that the shutdown completed without
		// any issues.
		app.wg.Wait()
		shutdownError <- nil
	}()

	// Likewise log a "starting server" message.
	// Again, we use the PrintInfo() method to write a "starting server" message at the
	// INFO level. But this time we pass a map containing additional properties (the
	// operating environment and server address) as the final parameter.
	app.logger.Infow("starting server", "address", srv.Addr, "environment", app.config.Environment)

	// Calling Shutdown() on our server will cause ListenAndServe() to immediately
	// return a http.ErrServerClosed error. So if we see this error, it is actually a
	// good thing and an indication that the graceful shutdown has started. So we check
	// specifically for this, only returning the error if it is NOT http.ErrServerClosed.
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	// Otherwise, we wait to receive the return value from Shutdown() on the
	// shutdownError channel. If return value is an error, we know that there was a
	// problem with the graceful shutdown and we return the error.
	err = <-shutdownError
	if err != nil {
		return err
	}

	// At this point we know that the graceful shutdown completed successfully and we
	// log a "stopped server" message.
	app.logger.Infow("stopped server", "address", srv.Addr)

	return nil
}
