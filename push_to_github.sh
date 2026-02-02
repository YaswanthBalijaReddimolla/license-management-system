#!/bin/bash

# Script to push License Management System to GitHub
# Usage: ./push_to_github.sh

GITHUB_USERNAME="yaswanthbalijareddimolla"
REPO_NAME="license-management-system"

echo "🚀 Preparing to push to GitHub..."
echo ""

# Check if remote already exists
if git remote get-url origin &>/dev/null; then
    echo "✅ Remote 'origin' already exists"
    git remote -v
else
    echo "📝 Adding GitHub remote..."
    git remote add origin https://github.com/${GITHUB_USERNAME}/${REPO_NAME}.git
    echo "✅ Remote added"
fi

# Rename branch to main if needed
CURRENT_BRANCH=$(git branch --show-current)
if [ "$CURRENT_BRANCH" != "main" ]; then
    echo "📝 Renaming branch to 'main'..."
    git branch -M main
fi

echo ""
echo "📤 Pushing to GitHub..."
echo ""

# Push to GitHub
if git push -u origin main; then
    echo ""
    echo "✅ Successfully pushed to GitHub!"
    echo ""
    echo "🌐 Repository URL:"
    echo "   https://github.com/${GITHUB_USERNAME}/${REPO_NAME}"
    echo ""
    echo "📋 Next steps:"
    echo "   1. Go to https://github.com/${GITHUB_USERNAME}/${REPO_NAME}"
    echo "   2. Verify all files are uploaded"
    echo "   3. Update README.md if needed"
    echo ""
else
    echo ""
    echo "❌ Push failed!"
    echo ""
    echo "Possible reasons:"
    echo "  1. Repository doesn't exist on GitHub yet"
    echo "  2. Authentication issue"
    echo ""
    echo "To create the repository:"
    echo "  1. Go to https://github.com/new"
    echo "  2. Repository name: ${REPO_NAME}"
    echo "  3. Description: 'License Management System API'"
    echo "  4. Choose Public or Private"
    echo "  5. DO NOT initialize with README (we already have one)"
    echo "  6. Click 'Create repository'"
    echo "  7. Run this script again"
    echo ""
    echo "For authentication:"
    echo "  - Use GitHub CLI: gh auth login"
    echo "  - Or set up SSH keys"
    echo ""
fi
