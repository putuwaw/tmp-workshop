echo "Setting up agent skills for Go..."
curl -s "https://api.github.com/repos/samber/cc-skills-golang/git/trees/main?recursive=1" | \
grep 'SKILL.md"' | awk -F'"' '{print $4}' | \
while read -r file_path; do
    skill_dir=$(dirname "$file_path")
    
    echo "Installing skill from remote path: $skill_dir..."
    
    echo "y" | gemini skills install https://github.com/samber/cc-skills-golang.git --path "$skill_dir" --scope workspace
done

echo "Setting up golangci-lint for hooks..."
if ! command -v golangci-lint &> /dev/null
then
    echo "golangci-lint could not be found. Installing golangci-lint..."
    curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.11.4
else
    echo "golangci-lint is already installed."
fi
