-----

# Privatedns API Documentation

## Introduction

**Privatedns** is a private, lightweight DNS server designed for educational purposes. It provides a simple API to create, manage, and resolve domain name records. The entire server is managed through a command-line interface, allowing you to quickly spin up a personal DNS hosting environment.

You can create your own private domain name system which can be further used on browsers using our sdk

The application is started from the command line, requires a secret admin key for managing records, and exposes a set of RESTful API endpoints.

-----

## Getting Started

To run the server, execute the binary from your terminal, providing a secret admin key as a required argument. This key will be used to authenticate all administrative actions.

```bash
# Run the server on the default port (8080) with your chosen admin key
./privatedns "your-secret-admin-key"

# Run on a custom port
./privatedns "your-secret-admin-key" --port 3000
```

-----

## Authentication

All administrative routes (`/domain/*`) are protected and require an `Authorization` header to be sent with each request.

The value of the header must be the **exact admin key** you provided when starting the server.

**Example using `curl`:**

```bash
curl -X POST http://localhost:8080/domain/create \
  -H "Content-Type: application/json" \
  -H "Authorization: your-secret-admin-key" \
  -d '{ ... }'
```

If the key is missing or invalid, the API will respond with a `401 Unauthorized` error.

-----

## Record Types

The `type` field in the API requests refers to the DNS record type. The supported types are:

  * `a`: **A** Record (maps a domain to an IPv4 address)
  * `aaaa`: **AAAA** Record (maps a domain to an IPv6 address)
  * `cname`: **CNAME** Record (maps a domain to another domain name)

-----

## API Endpoints

### Public Route

This endpoint is open and does not require authentication.

#### **`GET /resolve/:domain`**

Resolves a given domain name and returns its corresponding DNS record value and type.

  * **Method:** `GET`
  * **URL:** `/resolve/:domain`
  * **Auth:** Not Required

**Path Parameters:**
| Parameter | Type   | Description                | Example       |
|-----------|--------|----------------------------|---------------|
| `domain`  | string | The domain name to resolve. | `yourdomainname` |

**Success Response (`200 OK`):**

```json
{
    "value": "93.184.216.34",
    "type": 0
}
```

**Error Response (`400 Bad Request`):**
*This is returned if the domain does not exist in the registry.*

```json
{
    "error": "pogreb: key not found"
}
```

-----

### Admin Routes

These endpoints require the `Authorization` header as described in the Authentication section.

#### **`POST /domain/create`**

Creates a new DNS record in the registry.

  * **Method:** `POST`
  * **URL:** `/domain/create`
  * **Auth:** Required

**Request Body:**

```json
{
    "domain": "new-domain-name",
    "value": "192.0.2.1",
    "type": 0
}
```

**Success Response (`200 OK`):**

```json
{
    "message": "Domain 'new-domain.com' added successfully"
}
```

**Error Response (`400 Bad Request`):**
*This is returned if the domain name is invalid.*

```json
{
    "error": "Invalid domain name"
}
```

-----

#### **`POST /domain/update`**

Updates an existing DNS record.

  * **Method:** `POST`
  * **URL:** `/domain/update`
  * **Auth:** Required

**Request Body:**

```json
{
    "domain": "new-domain-name",
    "value": "2001:db8::1",
    "new_type": 1
}
```

**Success Response (`200 OK`):**

```json
{
    "message": "Domain 'new-domain.com' updated successfully"
}
```

-----

#### **`POST /domain/delete`**

Deletes a DNS record from the registry.

  * **Method:** `POST`
  * **URL:** `/domain/delete`
  * **Auth:** Required

**Request Body:**

```json
{
    "domain": "new-domain-name"
}
```

**Success Response (`200 OK`):**

```json
{
    "message": "Domain 'new-domain.com' deleted successfully"
}
```
