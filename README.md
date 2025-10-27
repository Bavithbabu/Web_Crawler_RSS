# Web_Crawler_RSS

Crawler that fetches blog posts from publisher.

Status
- Works, but there are some development changes present in the codebase. Verify functionality locally before deploying to production.

Prerequisites
- Go 1.18+ (Go 1.20 recommended)

Build
- From the repository root:

  go build -o web_crawler

Run
- Simple run (if the project has a main package at the repository root):

  go run .

- Or run the built binary:

  ./web_crawler

- If the repository uses a cmd/ subpackage, run the appropriate command from its folder, e.g.: 

  go run ./cmd/<your-cmd>

Configuration
- The project may accept command-line flags or configuration inside source files. Inspect the code (search for flag, os.Getenv, or configuration structs) to find available options.

Example
- Build and run quickly:

  go build -o web_crawler && ./web_crawler

Development notes
- There are some development changes in the repository, but the program runs. If you encounter issues:
  - Run with increased logging (if available) or add log statements.
  - Run `go test ./...` to run available tests.
  - Inspect recent commits for in-progress features.

Contributing
- Contributions are welcome. Please open an issue or submit a pull request with a clear description of changes and tests where appropriate.

License
- No license file detected in the repository. Add a LICENSE file if you want to define how this project may be used.

Contact
- Repository owner: @Bavithbabu

Notes
- This README is intentionally short. If you want a more detailed README (architecture overview, example feeds, Dockerfile, CI info), tell me which details you want and I will update it.