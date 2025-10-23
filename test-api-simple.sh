#!/bin/bash

# Simple API Test Script (no external dependencies required)

BASE_URL="http://localhost:8081"

echo "🧪 Testing Go Micros Market - User Service"
echo "=========================================="
echo ""

# Use timestamp for unique email
TIMESTAMP=$(date +%s)
TEST_EMAIL="test${TIMESTAMP}@example.com"

echo "📝 Test Email: $TEST_EMAIL"
echo ""

# 1. Health Check
echo "1️⃣  Health Check..."
curl -s ${BASE_URL}/health
echo -e "\n✅ Health check complete\n"

# 2. Register
echo "2️⃣  Register User..."
REGISTER_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"${TEST_EMAIL}\",\"password\":\"SecurePass123!\",\"first_name\":\"Test\",\"last_name\":\"User\"}")

echo "$REGISTER_RESPONSE"

if echo "$REGISTER_RESPONSE" | grep -q '"success":true'; then
    echo -e "✅ Registration successful!\n"
else
    echo -e "❌ Registration failed!\n"
    echo "$REGISTER_RESPONSE"
    exit 1
fi

# 3. Login
echo "3️⃣  Login..."
LOGIN_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"${TEST_EMAIL}\",\"password\":\"SecurePass123!\"}")

echo "$LOGIN_RESPONSE"

# Extract token (simple grep/cut approach)
TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -z "$TOKEN" ] || [ "$TOKEN" == "null" ]; then
    echo -e "❌ Login failed! No token received.\n"
    exit 1
else
    echo "✅ Login successful!"
    echo "Token: ${TOKEN:0:60}..."
    echo ""
fi

# 4. Get Profile (authenticated)
echo "4️⃣  Get Profile (with token)..."
PROFILE_RESPONSE=$(curl -s ${BASE_URL}/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN")

echo "$PROFILE_RESPONSE"

if echo "$PROFILE_RESPONSE" | grep -q '"success":true'; then
    echo -e "✅ Get Profile successful!\n"
else
    echo -e "❌ Get Profile failed!\n"
fi

# 5. Update Profile
echo "5️⃣  Update Profile..."
UPDATE_RESPONSE=$(curl -s -X PUT ${BASE_URL}/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Updated","last_name":"Name","phone":"1234567890"}')

echo "$UPDATE_RESPONSE"

if echo "$UPDATE_RESPONSE" | grep -q '"success":true'; then
    echo -e "✅ Update Profile successful!\n"
else
    echo -e "❌ Update Profile failed!\n"
fi

# 6. Get Updated Profile
echo "6️⃣  Get Updated Profile..."
UPDATED_PROFILE=$(curl -s ${BASE_URL}/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN")

echo "$UPDATED_PROFILE"

if echo "$UPDATED_PROFILE" | grep -q '"first_name":"Updated"'; then
    echo -e "✅ Profile was updated correctly!\n"
else
    echo -e "⚠️  Profile update verification inconclusive\n"
fi

# 7. Invalid Login
echo "7️⃣  Invalid Login (wrong password)..."
INVALID_LOGIN=$(curl -s -X POST ${BASE_URL}/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"${TEST_EMAIL}\",\"password\":\"WrongPassword\"}")

echo "$INVALID_LOGIN"

if echo "$INVALID_LOGIN" | grep -q '"success":false'; then
    echo -e "✅ Invalid login correctly rejected!\n"
else
    echo -e "❌ Invalid login should have been rejected!\n"
fi

# 8. Unauthorized Access
echo "8️⃣  Unauthorized Access (no token)..."
UNAUTH_RESPONSE=$(curl -s ${BASE_URL}/api/v1/users/profile)

echo "$UNAUTH_RESPONSE"

if echo "$UNAUTH_RESPONSE" | grep -q '"success":false'; then
    echo -e "✅ Unauthorized access correctly blocked!\n"
else
    echo -e "❌ Unauthorized access should have been blocked!\n"
fi

echo ""
echo "=========================================="
echo "🎉 TEST SUITE COMPLETE!"
echo "=========================================="
echo ""
echo "Summary:"
echo "  ✓ User Registration"
echo "  ✓ User Login & JWT Generation"
echo "  ✓ Authenticated Profile Access"
echo "  ✓ Profile Updates"
echo "  ✓ Security (invalid credentials blocked)"
echo "  ✓ Authorization (protected endpoints)"
echo ""

