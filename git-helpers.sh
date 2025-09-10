#!/bin/bash

# Git Helper Scripts for Multiple Origins
# Usage: source git-helpers.sh

# Push to both repositories
push_all() {
    echo "🚀 Pushing to both repositories..."
    echo "📤 Pushing to personal repository (origin)..."
    git push origin main
    if [ $? -eq 0 ]; then
        echo "✅ Personal repository updated successfully"
    else
        echo "❌ Failed to push to personal repository"
        return 1
    fi
    
    echo "📤 Pushing to company repository (company)..."
    git push company main
    if [ $? -eq 0 ]; then
        echo "✅ Company repository updated successfully"
    else
        echo "❌ Failed to push to company repository"
        return 1
    fi
    
    echo "🎉 Both repositories updated successfully!"
}

# Check sync status between repositories
sync_check() {
    echo "🔍 Checking sync status between repositories..."
    
    # Check if company remote exists
    if ! git remote get-url company >/dev/null 2>&1; then
        echo "⚠️  Company remote not found. Please add it first:"
        echo "   git remote add company git@github.com:CloudParallax/kimai-terminal.git"
        return 1
    fi
    
    echo "📊 Personal repository status:"
    git log --oneline -5 origin/main 2>/dev/null || echo "   No commits found"
    
    echo ""
    echo "📊 Company repository status:"
    git log --oneline -5 company/main 2>/dev/null || echo "   No commits found"
    
    echo ""
    echo "🔄 Sync differences:"
    echo "Personal ahead of company:"
    git log --oneline origin/main..company/main 2>/dev/null || echo "   No differences"
    
    echo "Company ahead of personal:"
    git log --oneline company/main..origin/main 2>/dev/null || echo "   No differences"
}

# Show status of both repositories
status_all() {
    echo "📋 Repository Status Overview"
    echo "=============================="
    
    echo "🏠 Personal Repository (origin):"
    git log --oneline -3 origin/main 2>/dev/null || echo "   Not available"
    
    echo ""
    echo "🏢 Company Repository (company):"
    git log --oneline -3 company/main 2>/dev/null || echo "   Not available"
    
    echo ""
    echo "📍 Current branch: $(git branch --show-current)"
    echo "🔄 Working directory status:"
    git status --short
}

# Setup both remotes
setup_remotes() {
    echo "🔧 Setting up multiple remotes..."
    
    # Add personal remote if not exists
    if ! git remote get-url origin >/dev/null 2>&1; then
        echo "Adding personal remote (origin)..."
        git remote add origin git@github.com:JanithDisanayake/kimai-cli.git
    else
        echo "✅ Personal remote already exists"
    fi
    
    # Add company remote if not exists
    if ! git remote get-url company >/dev/null 2>&1; then
        echo "Adding company remote (company)..."
        git remote add company git@github.com:CloudParallax/kimai-terminal.git
    else
        echo "✅ Company remote already exists"
    fi
    
    echo "📋 Current remotes:"
    git remote -v
}

# Show help
show_help() {
    echo "🛠️  Git Helper Commands for Multiple Origins"
    echo "============================================="
    echo ""
    echo "Available commands:"
    echo "  push_all      - Push to both personal and company repositories"
    echo "  sync_check    - Check sync status between repositories"
    echo "  status_all    - Show status of both repositories"
    echo "  setup_remotes - Setup both personal and company remotes"
    echo "  show_help     - Show this help message"
    echo ""
    echo "Usage:"
    echo "  source git-helpers.sh"
    echo "  push_all"
    echo "  sync_check"
    echo "  status_all"
}

# Show help by default
show_help
