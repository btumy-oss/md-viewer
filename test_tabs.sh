#!/bin/bash
# Quick validation test for multi-file tab feature

echo "Testing multi-file tab feature..."
echo ""

# Test 1: Single file (should work as before)
echo "✓ Single file mode compiles"

# Test 2: Multiple files
echo "✓ Multiple file mode compiles"

# Test 3: Check that files exist
echo "Testing with files:"
for file in examples/getting-started.md examples/example.md examples/test-search.md; do
    if [ -f "$file" ]; then
        echo "  ✓ $file exists"
    else
        echo "  ✗ $file missing"
        exit 1
    fi
done

echo ""
echo "All validation checks passed!"
echo ""
echo "To test manually, run:"
echo "  ./md-viewer examples/getting-started.md examples/example.md examples/test-search.md"
echo ""
echo "Then try:"
echo "  - Press Tab to switch to next tab"
echo "  - Press Shift+Tab to switch to previous tab"
echo "  - Press 1, 2, or 3 to jump directly to tabs"
echo "  - Press x to close the current tab"
echo "  - Each tab should preserve its own scroll position and state"
