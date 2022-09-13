#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "=== Testing Habit Tracker API ==="

echo "1. Creating habits..."
HABIT1_ID=$(curl -s -X POST $BASE_URL/habits \
  -H "Content-Type: application/json" \
  -d '{"name": "Drink Water", "description": "Drink 8 glasses of water daily"}' \
  | jq -r '.id')
echo "Created habit with ID: $HABIT1_ID"

HABIT2_ID=$(curl -s -X POST $BASE_URL/habits \
  -H "Content-Type: application/json" \
  -d '{"name": "Exercise", "description": "30 minutes of exercise"}' \
  | jq -r '.id')
echo "Created habit with ID: $HABIT2_ID"

echo -e "\n2. Getting all habits..."
curl -s -X GET $BASE_URL/habits | jq '.'

echo -e "\n3. Getting specific habit..."
curl -s -X GET $BASE_URL/habits/$HABIT1_ID | jq '.'

echo -e "\n4. Checking in habits..."
curl -s -X POST $BASE_URL/habits/$HABIT1_ID/checkin \
  -H "Content-Type: application/json" \
  -d '{"completed": true}' | jq '.'

curl -s -X POST $BASE_URL/habits/$HABIT1_ID/checkin \
  -H "Content-Type: application/json" \
  -d '{"date": "2022-09-10", "completed": true}' | jq '.'

echo -e "\n5. Getting habit entries..."
curl -s -X GET $BASE_URL/habits/$HABIT1_ID/entries | jq '.'

echo -e "\n6. Getting habit stats..."
curl -s -X GET $BASE_URL/habits/$HABIT1_ID/stats | jq '.'

echo -e "\n7. Updating habit..."
curl -s -X PUT $BASE_URL/habits/$HABIT1_ID \
  -H "Content-Type: application/json" \
  -d '{"name": "Drink More Water", "description": "Drink 10 glasses of water daily"}' | jq '.'

echo -e "\n8. Deleting habit..."
curl -s -X DELETE $BASE_URL/habits/$HABIT2_ID
echo "Deleted habit $HABIT2_ID"

echo -e "\n=== Test completed ==="