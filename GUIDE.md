# Step to start rest api with go

### Setup the project

1. Initialize go project: `go mod init github.com/raselofficial/student-api `
2. The Root directory of the project is `cmd/students-api/main.go`
3. Create config/local.yaml

```yaml
env: "dev"
storage_path: "storage/storage.db"
http_server:
  address: "localhost:8082"
```

3. Create storage/storage.db
4. Add the config directory to the .gitignore file

```bash
storage
/config
```

### Serialize the config file into a struct so that when the project starts, the config file is read and the struct is populated.

5. Create a internal directory to handle all the project internal code

```bash
internal/
```

6. Create Config struct in internal/config/config.go. use golan cleanenv to serialize the the config file into the struct. search golan cleanenv.

```bash
go get -u github.com/ilyakaznacheev/cleanenv
```

```go

package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Addr string `yaml:"address" env-required:"true"`
}

type ConfigStruct struct {
	Env         string     `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	StoragePath string     `yaml:"storage_path" env-required:"true"`
	HttpServer  HttpServer `yaml:"http_server"`
}

// the MustLoad function return the Config pointer
func MustLoad() *ConfigStruct {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")

	println(`The Config Path location is`, configPath)

	// Check if the config path not available then get the env from the flag
	if configPath == "" {
		flags := flag.String("config", "", "path t the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("config path is required")
		}
	}

	// Check if the config path exists and check the error is isNotExist
	if info, err := os.Stat(configPath); os.IsNotExist((err)) {
		println(`Config Path Info: `, info)
		log.Fatalf("config file does not exist %s", configPath)
	}

	// Read the config
	var cfg ConfigStruct

	if err := cleanenv.ReadConfig("config.yml", &cfg); err != nil {
		log.Fatalf("can not read config file: %s", err.Error())
	}

	return &cfg

}

```

Now we will use the ConfigStruct to use the config.

7. Load the MustLoad function on the main.go. Because the main.go is the entrypoint of the application

````go
	cfg := config.MustLoad()
	```
8 Setup the router
```go
server := http.Server{
		Addr:    cfg.HttpServer.Addr,
		Handler: router,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Failed to start server")
	}
````

9: Handle graceful shutdown

````go

	// Block and wait until something is sent to the done channel
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed to start server")
		}
	}()

	<-done
	slog.Info("Shutting down the server!")

	// Shutdown the server gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("Error", err.Error()))
	}

	slog.Info("Server shutdown successfully")
	```
````

### Create api handler

10. sample handler

```go
package student

import "net/http"

func New() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to the student api"))
	}

}
```

10. JSON parser

parser

```go
	err := json.NewDecoder(r.Body).Decode(&student)

		// Check if no input in the request body
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("The data is empty")))
			return
		}

```

validator:

```go

func ValidationError(errs validator.ValidationErrors) Response {
	var errMsg []string

	for _, e := range errs {
		switch e.ActualTag() {

		case "required":
			errMsg = append(errMsg, fmt.Sprintf("field %s is required field", e.Field()))

		default:
			errMsg = append(errMsg, fmt.Sprintf("field %s is %s", e.Field(), e.ActualTag()))
		}
	}

	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsg, ", "),
	}
}

```

uses:

```go
		// Request validation
		if err := validator.New().Struct(student); err != nil {

			validateErrs := err.(validator.ValidationErrors) // type assertion
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}


```
