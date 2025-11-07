# Caching Proxy Server

A high-performance HTTP caching proxy server built with Go and Gin framework. This project was implemented as part of the [roadmap.sh](https://roadmap.sh/projects/caching-server) project challenge.

## 🚀 Features

- **HTTP Request Caching**: Caches responses from the origin server to improve performance
- **Configurable Cache TTL**: Default cache time-to-live of 60 seconds
- **Cache Invalidation**: Option to clear the entire cache on server start
- **Lightweight**: Built with Go for high performance and low memory footprint
- **Simple Configuration**: Easy to set up and run with command-line flags

## 📦 Prerequisites

- Go 1.16 or higher
- Git (for cloning the repository)

## 🛠 Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/Fonate-Michael/Caching-Proxy-Server.git
   cd Caching-Proxy-Server
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

## 🚀 Usage

### Basic Usage

```bash
go run main.go --origin https://dummyjson.com --port 8080
```

### Command Line Options

- `--port`: Port to run the proxy server on (default: 8000)
- `--origin`: Origin URL to forward requests to (required)
- `--clear-cache`: Clear the cache on server start (default: false)

### Example

To run the proxy server on port 8080 and forward requests to `https://dummyjson.com`:

```bash
go run main.go --origin https://dummyjson.com --port 8080
```

## 📚 How It Works

1. The proxy server receives an HTTP request
2. It checks if the requested URL exists in the cache and is not expired
3. If cached (HIT), it returns the cached response immediately
4. If not cached (MISS), it forwards the request to the origin server
5. The response is cached for future requests with a TTL of 60 seconds
6. Subsequent requests for the same URL within the TTL will be served from cache

## 🧪 Testing

You can test the proxy server using `curl` or any HTTP client:

```bash
# First request (will be a MISS)
curl -v http://localhost:8080/products

# Subsequent requests within TTL (will be a HIT)
curl -v http://localhost:8080/products
```

The response will include an `X-Cache` header indicating whether the response was served from cache (`HIT`) or fetched from the origin (`MISS`).



## 🙏 Acknowledgments

- This project was implemented as part of the [roadmap.sh](https://roadmap.sh/projects/caching-server) project challenge.
- Built with [Gin](https://github.com/gin-gonic/gin) web framework.

## 📝 Note

This is an educational project. For production use, consider adding:
- Request/response validation
- Rate limiting
- More sophisticated cache eviction policies
- Metrics and monitoring
- Support for different cache backends (e.g., Redis, Memcached)
