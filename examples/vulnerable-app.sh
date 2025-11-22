# Vulnerable Application Demo
# This script demonstrates common credential exposure patterns
# that TraceLess will detect
#
# ⚠️ FOR TESTING ONLY - Never use these patterns in real applications!

echo "🎭 Starting Vulnerable Application Demo"
echo "This demonstrates patterns that TraceLess will detect"
echo ""

# Example 1: Database password in environment
echo "📌 Example 1: Setting database credentials in environment..."
export DB_PASSWORD="super_secret_password_123"
export MYSQL_ROOT_PASSWORD="root_password_456"
export POSTGRES_PASSWORD="pg_secret_789"

# Example 2: API keys in environment
echo "📌 Example 2: Setting API keys in environment..."
export API_KEY="sk_live_1234567890abcdefghijklmnop"
export AWS_SECRET_ACCESS_KEY="wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
export STRIPE_SECRET_KEY="sk_test_51234567890"

# Example 3: JWT secret
echo "📌 Example 3: Setting JWT secret..."
export JWT_SECRET="my_super_secret_jwt_signing_key"

# Example 4: OAuth secrets
echo "📌 Example 4: Setting OAuth secrets..."
export GITHUB_TOKEN="ghp_1234567890abcdefghijklmnopqrstuvwxyz"
export OAUTH_CLIENT_SECRET="oauth_secret_abc123"

# Example 5: Start a simple process with these variables
echo "📌 Example 5: Starting vulnerable process..."
echo "Process will run for 30 seconds..."

# Simple background process that keeps environment variables in memory
(
  while true; do
    sleep 1
  done
) &

VULNERABLE_PID=$!

echo ""
echo "✅ Vulnerable application started (PID: $VULNERABLE_PID)"
echo ""
echo "🔍 Now run TraceLess to detect these exposures:"
echo "   export TRACELESS_AUTHORIZED=yes"
echo "   ./traceless -pid $VULNERABLE_PID"
echo ""
echo "Or scan all processes:"
echo "   ./traceless"
echo ""
echo "Press Ctrl+C to stop the vulnerable process and exit"
echo ""

# Wait and then cleanup
trap "kill $VULNERABLE_PID 2>/dev/null; echo ''; echo '🧹 Cleaned up vulnerable process'; exit 0" INT TERM

wait $VULNERABLE_PID
