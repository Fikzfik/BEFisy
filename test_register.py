import requests
import json
import sys

url = "http://localhost:3000/api/auth/register"
payload = {
    "name": "Test User",
    "email": "test7@example.com",
    "password": "password123",
    "phone": "08123456789"
}
headers = {
    "Content-Type": "application/json"
}

try:
    response = requests.post(url, data=json.dumps(payload), headers=headers)
    print(f"Status Code: {response.status_code}")
    print(f"Response Body: {response.text}")
    if response.status_code == 201:
        print("SUCCESS: User registered correctly.")
    else:
        print("FAILURE: Registration failed.")
except Exception as e:
    print(f"Error: {e}")
    sys.exit(1)
