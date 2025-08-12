package stub

import (
	"errors"
	"net/http"
)

// ApplicationStub implementa a interface Application para testes
// Permite simular diferentes cenários de comportamento da aplicação
type ApplicationStub struct {
	setupError    error
	runError      error
	tearDownError error
	isSetUp       bool
	isRunning     bool
	port          string
}

// NewApplicationStub cria uma nova instância do stub
func NewApplicationStub() *ApplicationStub {
	return &ApplicationStub{
		port: ":8080",
	}
}

// WithSetupError configura o stub para retornar erro no Setup
func (s *ApplicationStub) WithSetupError(err error) *ApplicationStub {
	s.setupError = err
	return s
}

// WithRunError configura o stub para retornar erro no Run
func (s *ApplicationStub) WithRunError(err error) *ApplicationStub {
	s.runError = err
	return s
}

// WithTearDownError configura o stub para retornar erro no TearDown
func (s *ApplicationStub) WithTearDownError(err error) *ApplicationStub {
	s.tearDownError = err
	return s
}

// WithPort configura a porta que a aplicação simulada usará
func (s *ApplicationStub) WithPort(port string) *ApplicationStub {
	s.port = port
	return s
}

// SetUp simula o setup da aplicação
func (s *ApplicationStub) SetUp() error {
	if s.setupError != nil {
		return s.setupError
	}
	s.isSetUp = true
	return nil
}

// Run simula a execução da aplicação
// Diferente da implementação real, não bloqueia - retorna imediatamente
func (s *ApplicationStub) Run() error {
	if !s.isSetUp {
		return errors.New("application not set up")
	}
	if s.runError != nil {
		return s.runError
	}
	s.isRunning = true
	return nil
}

// TearDown simula o cleanup da aplicação
func (s *ApplicationStub) TearDown() error {
	if s.tearDownError != nil {
		return s.tearDownError
	}
	s.isRunning = false
	s.isSetUp = false
	return nil
}

// IsSetUp retorna se a aplicação foi configurada (método adicional para testes)
func (s *ApplicationStub) IsSetUp() bool {
	return s.isSetUp
}

// IsRunning retorna se a aplicação está rodando (método adicional para testes)
func (s *ApplicationStub) IsRunning() bool {
	return s.isRunning
}

// GetPort retorna a porta configurada (método adicional para testes)
func (s *ApplicationStub) GetPort() string {
	return s.port
}

// HTTPServerStub simula um servidor HTTP para testes de integração
type HTTPServerStub struct {
	started   bool
	responses map[string]HTTPResponse
}

// HTTPResponse representa uma resposta HTTP simulada
type HTTPResponse struct {
	StatusCode int
	Body       string
	Headers    map[string]string
}

// NewHTTPServerStub cria um novo stub de servidor HTTP
func NewHTTPServerStub() *HTTPServerStub {
	return &HTTPServerStub{
		responses: make(map[string]HTTPResponse),
	}
}

// WithResponse configura uma resposta para uma rota específica
func (h *HTTPServerStub) WithResponse(route string, response HTTPResponse) *HTTPServerStub {
	h.responses[route] = response
	return h
}

// Start simula o início do servidor
func (h *HTTPServerStub) Start() error {
	h.started = true
	return nil
}

// Stop simula a parada do servidor
func (h *HTTPServerStub) Stop() error {
	h.started = false
	return nil
}

// IsStarted retorna se o servidor está rodando
func (h *HTTPServerStub) IsStarted() bool {
	return h.started
}

// SimulateRequest simula uma requisição HTTP
func (h *HTTPServerStub) SimulateRequest(method, route string) HTTPResponse {
	key := method + " " + route
	if response, exists := h.responses[key]; exists {
		return response
	}
	
	// Resposta padrão para rotas não configuradas
	return HTTPResponse{
		StatusCode: http.StatusNotFound,
		Body:       `{"status": "Not Found", "message": "route not configured"}`,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}
}
