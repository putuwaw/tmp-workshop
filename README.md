# id-dvt-fazz-workshop

## Development
1. Install Gemini CLI
2. Install Go and Rails or use Docker
3. Clone the repository 
4. Setup or reload skill
5. Start development

Start the app:
```bash
docker compose up
```

OpenAPI Swagger:
```bash
docker run -p 8000:8080 \
  -e SWAGGER_JSON=/workspace/backend/api/openapi.yaml \
  -v $(pwd):/workspace \
  swaggerapi/swagger-ui
```