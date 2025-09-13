# Contributing to Custom HTTP Server

Thank you for your interest in contributing to this project! This document provides guidelines and information for contributors.

## 🤝 How to Contribute

### Reporting Issues

1. Check if the issue already exists
2. Use the issue template
3. Provide clear reproduction steps
4. Include system information (OS, Go version)

### Suggesting Enhancements

1. Open an issue with the "enhancement" label
2. Describe the proposed feature
3. Explain the use case and benefits
4. Consider implementation complexity

### Code Contributions

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## 🛠️ Development Setup

### Prerequisites

- Go 1.24.4 or later
- Git
- Make (optional, for using Makefile)

### Setup Steps

1. **Clone your fork:**

   ```bash
   git clone https://github.com/YOUR_USERNAME/custom_http.git
   cd custom_http
   ```

2. **Install dependencies:**

   ```bash
   make deps
   # or
   go mod tidy
   ```

3. **Install development tools:**

   ```bash
   make install-tools
   ```

4. **Run tests:**
   ```bash
   make test
   ```

## 📝 Code Style

### Go Code Style

- Follow standard Go formatting (`go fmt`)
- Use meaningful variable and function names
- Add comments for exported functions and types
- Keep functions focused and small
- Use `golangci-lint` for code quality

### Commit Messages

Use conventional commit format:

```
type(scope): description

[optional body]

[optional footer]
```

Types:

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Examples:

```
feat(server): add graceful shutdown support
fix(parser): handle malformed request lines
docs(readme): update installation instructions
```

## 🧪 Testing

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test ./internal/headers
```

### Writing Tests

- Write tests for new functionality
- Aim for high test coverage
- Use table-driven tests where appropriate
- Test both success and error cases
- Mock external dependencies

### Test Structure

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        input    InputType
        expected ExpectedType
    }{
        {
            name:     "valid case",
            input:    validInput,
            expected: expectedOutput,
        },
        // ... more test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := FunctionName(tt.input)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

## 📋 Pull Request Process

### Before Submitting

1. **Ensure tests pass:**

   ```bash
   make test
   ```

2. **Run linter:**

   ```bash
   make lint
   ```

3. **Format code:**

   ```bash
   make fmt
   ```

4. **Update documentation** if needed

### PR Description

Include:

- Description of changes
- Related issues
- Testing performed
- Screenshots (if applicable)

### Review Process

- All PRs require review
- Address feedback promptly
- Keep PRs focused and small
- Update documentation as needed

## 🐛 Bug Reports

When reporting bugs, include:

1. **Environment:**

   - OS and version
   - Go version
   - Browser (if applicable)

2. **Steps to reproduce:**

   - Clear, numbered steps
   - Expected vs actual behavior

3. **Additional context:**
   - Error messages
   - Logs
   - Screenshots

## 💡 Feature Requests

When suggesting features:

1. **Use case:** Why is this needed?
2. **Proposed solution:** How should it work?
3. **Alternatives:** Other approaches considered?
4. **Additional context:** Any other relevant information

## 📚 Documentation

### Code Documentation

- Document all exported functions and types
- Use clear, concise language
- Include examples for complex functions
- Follow Go documentation conventions

### README Updates

- Keep installation instructions current
- Update feature list for new additions
- Include usage examples
- Maintain project structure documentation

## 🏷️ Release Process

Releases are managed through GitHub releases:

1. Update version numbers
2. Update CHANGELOG.md
3. Create release tag
4. Generate release notes

## ❓ Questions?

- Open an issue for questions
- Use discussions for general topics
- Check existing issues first

## 📄 License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing! 🎉
