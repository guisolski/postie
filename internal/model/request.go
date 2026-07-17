package model

type (
	// BodyType identifies how a request body is encoded.
	BodyType string
	// AuthType identifies which authentication helper a request uses.
	AuthType string
	// APIKeyLocation identifies where an API key is placed on the request.
	APIKeyLocation string

	// KeyValue is a generic enabled name/value pair used for headers and params.
	KeyValue struct {
		Name    string `json:"name"`
		Value   string `json:"value"`
		Enabled bool   `json:"enabled"`
	}

	// Body describes a request body and how it should be encoded.
	Body struct {
		Type BodyType   `json:"type"`
		Raw  string     `json:"raw,omitempty"`
		Form []KeyValue `json:"form,omitempty"`
	}

	// Auth describes an authentication helper applied at send time.
	Auth struct {
		Type AuthType `json:"type"`

		Token string `json:"token,omitempty"`

		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`

		KeyName  string         `json:"keyName,omitempty"`
		KeyValue string         `json:"keyValue,omitempty"`
		KeyIn    APIKeyLocation `json:"keyIn,omitempty"`
	}

	// Request is a single HTTP request definition. Values may contain {{var}}
	// templates which are expanded against the active environment at send time;
	// the stored request always keeps the templates intact.
	Request struct {
		Name    string     `json:"name"`
		Method  string     `json:"method"`
		URL     string     `json:"url"`
		Params  []KeyValue `json:"params,omitempty"`
		Headers []KeyValue `json:"headers,omitempty"`
		Body    Body       `json:"body"`
		Auth    Auth       `json:"auth"`
	}
)

// Enumerated body, auth, and API-key-location values.
const (
	BodyNone BodyType = "none"
	BodyRaw  BodyType = "raw"
	BodyJSON BodyType = "json"
	BodyForm BodyType = "form"

	AuthNone   AuthType = "none"
	AuthBearer AuthType = "bearer"
	AuthBasic  AuthType = "basic"
	AuthAPIKey AuthType = "apikey"

	APIKeyHeader APIKeyLocation = "header"
	APIKeyQuery  APIKeyLocation = "query"
)

// NewRequest returns a sensible empty GET request.
func NewRequest() *Request {
	return &Request{
		Name:   "New Request",
		Method: "GET",
		Body:   Body{Type: BodyNone},
		Auth:   Auth{Type: AuthNone},
	}
}
