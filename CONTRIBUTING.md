# Contributing to Golang API Project

Thank you for considering contributing to this project! This document provides guidelines for contributing.

## How to Contribute

### 1. Fork the Repository
- Click the "Fork" button on the repository page
- Clone your fork locally

### 2. Create a Feature Branch
```bash
git checkout -b feature/your-feature-name
```

### 3. Make Your Changes
- Keep commits small and focused
- Write clear commit messages
- Follow the existing code style
- Add comments to explain complex logic

### 4. Test Your Changes
```bash
go test ./...
```

### 5. Push to Your Fork
```bash
git push origin feature/your-feature-name
```

### 6. Submit a Pull Request
- Go to the original repository
- Click "New Pull Request"
- Select your feature branch
- Describe your changes clearly
- Wait for review

## Code Standards

### Naming Conventions
- Use CamelCase for functions and variables
- Use UPPER_CASE for constants
- Use clear, descriptive names

### Code Style
- Use `go fmt` for formatting
- Follow Go idioms and best practices
- Keep functions small and focused
- Write meaningful comments

### Commit Messages
```
Short description (50 chars or less)

Longer explanation if needed. Wrap at 72 characters.
- Bullet points are okay
- Use present tense
```

## Issues

### Reporting Bugs
1. Use a clear, descriptive title
2. Describe the exact steps to reproduce
3. Describe the observed behavior
4. Explain what you expected
5. Include screenshots if relevant

### Suggesting Enhancements
1. Use a clear, descriptive title
2. Provide a clear description
3. List examples
4. Explain why this would be useful

## Pull Request Process

1. **Create a branch** from `main`
2. **Make your changes** with clear commits
3. **Update documentation** if needed
4. **Add tests** for new functionality
5. **Ensure all tests pass** locally
6. **Squash commits** if needed
7. **Write a clear PR description**

## Development Setup

```bash
# Clone repository
git clone https://github.com/yourusername/golang-api-project.git
cd golang-api-project

# Install dependencies
go mod download

# Create .env file
cp .env.example .env

# Run application
go run cmd/main.go
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test ./repositories -v
```

## Code Review

The maintainers will review your PR and may:
- Ask for changes
- Request clarification
- Suggest improvements
- Approve and merge

## Community

- Be respectful and professional
- Welcome feedback and criticism
- Help others learn
- Give credit where it's due

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

Thank you for contributing! 🎉
