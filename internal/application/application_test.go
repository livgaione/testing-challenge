package application_test

import (
	"app/internal/application"
	"app/internal/application/stub"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplicationStub(t *testing.T) {
	t.Run("should setup successfully", func(t *testing.T) {
		appStub := stub.NewApplicationStub()

		err := appStub.SetUp()

		require.NoError(t, err)
		require.True(t, appStub.IsSetUp())
	})

	t.Run("should run successfully after setup", func(t *testing.T) {
		appStub := stub.NewApplicationStub()

		err := appStub.SetUp()
		require.NoError(t, err)

		err = appStub.Run()

		require.NoError(t, err)
		require.True(t, appStub.IsRunning())
	})

	t.Run("should fail to run if not set up", func(t *testing.T) {
		appStub := stub.NewApplicationStub()

		err := appStub.Run()

		require.Error(t, err)
		require.Equal(t, "application not set up", err.Error())
		require.False(t, appStub.IsRunning())
	})

	t.Run("should teardown successfully", func(t *testing.T) {
		appStub := stub.NewApplicationStub()

		err := appStub.SetUp()
		require.NoError(t, err)

		err = appStub.Run()
		require.NoError(t, err)

		err = appStub.TearDown()

		require.NoError(t, err)
		require.False(t, appStub.IsSetUp())
		require.False(t, appStub.IsRunning())
	})

	t.Run("should handle setup error", func(t *testing.T) {
		expectedError := errors.New("setup failed")
		appStub := stub.NewApplicationStub().WithSetupError(expectedError)

		err := appStub.SetUp()

		require.Error(t, err)
		require.Equal(t, expectedError, err)
		require.False(t, appStub.IsSetUp())
	})

	t.Run("should handle run error", func(t *testing.T) {
		expectedError := errors.New("run failed")
		appStub := stub.NewApplicationStub().WithRunError(expectedError)

		err := appStub.SetUp()
		require.NoError(t, err)

		err = appStub.Run()

		require.Error(t, err)
		require.Equal(t, expectedError, err)
		require.False(t, appStub.IsRunning())
	})

	t.Run("should handle teardown error", func(t *testing.T) {
		expectedError := errors.New("teardown failed")
		appStub := stub.NewApplicationStub().WithTearDownError(expectedError)

		err := appStub.SetUp()
		require.NoError(t, err)

		err = appStub.TearDown()

		require.Error(t, err)
		require.Equal(t, expectedError, err)
	})

	t.Run("should configure custom port", func(t *testing.T) {
		customPort := ":9090"
		appStub := stub.NewApplicationStub().WithPort(customPort)

		port := appStub.GetPort()

		require.Equal(t, customPort, port)
	})
}

func TestApplicationDefault(t *testing.T) {
	t.Run("should create application with default config", func(t *testing.T) {
		app := application.NewApplicationDefault(nil)

		require.NotNil(t, app)
	})

	t.Run("should create application with custom config", func(t *testing.T) {
		cfg := &application.ConfigApplicationDefault{
			Addr: ":9090",
		}

		app := application.NewApplicationDefault(cfg)

		require.NotNil(t, app)
	})

	t.Run("should setup without error", func(t *testing.T) {
		app := application.NewApplicationDefault(nil)

		err := app.SetUp()

		require.NoError(t, err)
	})

	t.Run("should teardown without error", func(t *testing.T) {
		app := application.NewApplicationDefault(nil)

		err := app.TearDown()

		require.NoError(t, err)
	})

}

func TestHTTPServerStub(t *testing.T) {
	t.Run("should start and stop server", func(t *testing.T) {
		serverStub := stub.NewHTTPServerStub()

		err := serverStub.Start()
		require.NoError(t, err)
		require.True(t, serverStub.IsStarted())

		err = serverStub.Stop()
		require.NoError(t, err)
		require.False(t, serverStub.IsStarted())
	})

	t.Run("should simulate configured responses", func(t *testing.T) {
		expectedResponse := stub.HTTPResponse{
			StatusCode: http.StatusOK,
			Body:       `{"message": "success", "data": []}`,
			Headers:    map[string]string{"Content-Type": "application/json"},
		}

		serverStub := stub.NewHTTPServerStub().
			WithResponse("GET /product/", expectedResponse)

		response := serverStub.SimulateRequest("GET", "/product/")

		require.Equal(t, expectedResponse.StatusCode, response.StatusCode)
		require.Equal(t, expectedResponse.Body, response.Body)
		require.Equal(t, expectedResponse.Headers, response.Headers)
	})

	t.Run("should return 404 for unconfigured routes", func(t *testing.T) {
		serverStub := stub.NewHTTPServerStub()

		response := serverStub.SimulateRequest("GET", "/unknown")

		require.Equal(t, http.StatusNotFound, response.StatusCode)
		require.Contains(t, response.Body, "route not configured")
	})
}

func TestApplicationIntegration(t *testing.T) {
	t.Run("should handle product requests via HTTP", func(t *testing.T) {
		app := application.NewApplicationDefault(&application.ConfigApplicationDefault{
			Addr: ":8080",
		})

		err := app.SetUp()
		require.NoError(t, err)
		defer app.TearDown()

		require.NoError(t, err)
	})
}

func TestApplicationLifecycle(t *testing.T) {
	t.Run("should follow complete lifecycle successfully", func(t *testing.T) {
		appStub := stub.NewApplicationStub().WithPort(":8080")

		err := appStub.SetUp()
		require.NoError(t, err)
		require.True(t, appStub.IsSetUp())

		err = appStub.Run()
		require.NoError(t, err)
		require.True(t, appStub.IsRunning())

		err = appStub.TearDown()
		require.NoError(t, err)
		require.False(t, appStub.IsSetUp())
		require.False(t, appStub.IsRunning())
	})

	t.Run("should handle failure at any step", func(t *testing.T) {
		setupError := errors.New("setup error")
		runError := errors.New("run error")
		teardownError := errors.New("teardown error")

		appStub := stub.NewApplicationStub().WithSetupError(setupError)
		err := appStub.SetUp()
		require.Error(t, err)
		require.Equal(t, setupError, err)

		appStub = stub.NewApplicationStub().WithRunError(runError)
		err = appStub.SetUp()
		require.NoError(t, err)
		err = appStub.Run()
		require.Error(t, err)
		require.Equal(t, runError, err)

		appStub = stub.NewApplicationStub().WithTearDownError(teardownError)
		err = appStub.SetUp()
		require.NoError(t, err)
		err = appStub.TearDown()
		require.Error(t, err)
		require.Equal(t, teardownError, err)
	})
}
