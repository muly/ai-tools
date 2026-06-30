# MCP integration

Configure Gemini Code Assist or other MCP clients to launch the server over stdio.

## Client configuration

```json
{
  "mcpServers": {
    "doc-serve-mcp": {
      "command": "/absolute/path/to/doc-serve-mcp",
      "args": ["--config", "/absolute/path/to/config.yaml"]
    }
  }
}
```

## Tools

### answer_question

Returns the single best documentation excerpt for a natural-language question.

### search_docs

Returns multiple ranked matches. Optional `limit` parameter (default 20).

## Error codes

Tool failures return `isError: true` with a code prefix in the message:

| Code | Meaning |
| --- | --- |
| `empty_question` | Blank question |
| `no_answer` | No matching documentation |
| `empty_query` | Blank search query |
| `no_results` | Zero search hits |
| `internal_error` | Backend failure |
