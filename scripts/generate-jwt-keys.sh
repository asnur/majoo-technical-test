#!/bin/bash

# Generate RSA key pair for JWT authentication
# This script generates private and public keys required for JWT token signing

set -e

PRIVATE_KEY_FILE="private.pem"
PUBLIC_KEY_FILE="public.pem"

echo "🔐 Generating RSA key pair for JWT authentication..."

# Generate private key (2048 bits)
openssl genrsa -out "$PRIVATE_KEY_FILE" 2048

# Generate public key from private key
openssl rsa -in "$PRIVATE_KEY_FILE" -pubout -out "$PUBLIC_KEY_FILE"

echo "✅ RSA key pair generated successfully!"
echo "📁 Private key: $PRIVATE_KEY_FILE"
echo "📁 Public key: $PUBLIC_KEY_FILE"
echo ""
echo "🔧 Next steps:"
echo "1. Update your .env file with the generated keys"
echo "2. For Docker: Update docker-compose.yml with the key content"
echo ""
echo "⚠️  IMPORTANT: Keep your private key secure and never commit it to version control!"

# Display the keys in a format ready for environment variables
echo ""
echo "📋 Copy these to your .env file:"
echo "ACCESS_TOKEN_RSA256_PRIVATE_KEY=\"$(awk 'NF {sub(/\r/, ""); printf "%s\\n",$0;}' $PRIVATE_KEY_FILE)\""
echo "ACCESS_TOKEN_RSA256_PUBLIC_KEY=\"$(awk 'NF {sub(/\r/, ""); printf "%s\\n",$0;}' $PUBLIC_KEY_FILE)\""