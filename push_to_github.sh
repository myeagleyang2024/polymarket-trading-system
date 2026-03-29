#!/bin/bash
echo "========================================"
echo "Polymarket Trading System - GitHub Push"
echo "========================================"
echo ""

echo "Step 1: Setting up Git remote..."
git remote remove origin 2>/dev/null
git remote add origin git@github.com:myeagleyang2024/polymarket-trading-system.git

echo ""
echo "Step 2: Pushing code to GitHub..."
echo ""

git push -u origin master

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ SUCCESS! Code pushed to GitHub."
    echo ""
    echo "Repository URL: https://github.com/myeagleyang2024/polymarket-trading-system"
    echo ""
else
    echo ""
    echo "❌ FAILED to push code."
    echo ""
    echo "Possible reasons:"
    echo "1. Repository doesn't exist yet"
    echo "2. Authentication failed"
    echo ""
    echo "Please manually create the repository first:"
    echo "1. Go to https://github.com/new"
    echo "2. Login with: myeagleyang2024 / seeU@2022"
    echo "3. Create repository: polymarket-trading-system"
    echo "4. Run this script again"
    echo ""
fi