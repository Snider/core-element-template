# Core Element Template

[![Build Status](https://img.shields.io/static/v1?label=build&message=passing&color=green)](https://github.com/your-username/core-element-template)
[![License](https://img.shields.io/badge/License-EUPL%201.2-blue.svg)](https://opensource.org/licenses/EUPL-1.2)

This repository is a template for developers to create custom HTML elements for the core web3 framework. It includes a Go backend, a Lit-based custom element, and a full release cycle configuration.

## Getting Started

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-username/core-element-template.git
    ```

2.  **Install the dependencies:**
    ```bash
    cd core-element-template
    go mod tidy
    cd ui
    npm install
    ```

3.  **Run the development server:**
    ```bash
    go run ./cmd/demo-cli serve
    ```
    This will start the Go backend and serve the Lit custom element.

## Building the Custom Element

To build the Lit custom element, run the following command:

```bash
cd ui
npm run build
```

This will create a JavaScript file in the `dist` directory that you can use in any HTML page.

## Architecture

This project follows a simple client-server architecture:

*   **Go Backend:** A lightweight Go server responsible for serving the frontend and providing a basic API. It uses the `cobra` library to create a command-line interface (CLI) for managing the server.
*   **Lit Frontend:** A single-page application (SPA) built with Lit. It's a custom HTML element that can be easily embedded in any web page.

This architecture was chosen for its simplicity and ease of development. It allows for a clean separation of concerns between the frontend and the backend, and it makes it easy to develop and deploy the two components independently.

## Configuration

The following environment variables can be used to configure the application:

| Variable      | Description                           | Default |
|---------------|---------------------------------------|---------|
| `API_PORT`    | The port the API server will listen on. | `8080`  |

## Contributing

We welcome contributions from the community. To contribute, please follow these steps:

1.  **Fork the repository.**
2.  **Create a new branch** for your feature or bug fix.
3.  **Commit your changes** with a clear and descriptive commit message.
4.  **Push your changes** to your fork.
5.  **Create a pull request** to the `main` branch of this repository.

Before submitting a pull request, please make sure that your changes are well-tested and that the code follows the existing style.

## License

This project is licensed under the EUPL-1.2 License - see the [LICENSE](LICENSE) file for details.
