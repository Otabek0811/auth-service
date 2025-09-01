CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TYPE "user_status" AS ENUM (
  'ACTIVE',
  'BLOCKED',
  'IN_VERIFY',
  'DELETED'
);

CREATE TYPE "methods" AS ENUM (
  'PUT',
  'POST',
  'GET',
  'DELETE',
  'PATCH'
);

CREATE TYPE "user_roles" AS ENUM (
  'SUPERADMIN',
  'ADMIN',
  'USER',
  'MANAGER'
);

CREATE TABLE IF NOT EXISTS "roles" (
    "id" UUID PRIMARY KEY NOT NULL,
    "name" user_roles NOT NULL UNIQUE,
    "description" varchar NOT NULL,
    "status" boolean NOT NULL DEFAULT true,
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
    );

CREATE TABLE IF NOT EXISTS "users" (
    "id" UUID PRIMARY KEY NOT NULL,
    "name" varchar NOT NULL,
    "phone_number" varchar NOT NULL UNIQUE,
    "username" varchar NOT NULL UNIQUE,
    "email" varchar NOT NULL UNIQUE,
    "password" text NOT NULL,
    "image" varchar NOT NULL DEFAULT '',
    "status" user_status NOT NULL,
    "address" varchar NOT NULL,
    "role_id" UUID NOT NULL REFERENCES "roles" ("id"),
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "created_by" UUID NOT NULL REFERENCES "users" ("id"),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_by" UUID NOT NULL REFERENCES "users" ("id"),
    "is_deleted" boolean NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS "permissions" (
    "id" UUID PRIMARY KEY NOT NULL,
    "name" varchar NOT NULL UNIQUE,
    "description" varchar NOT NULL,
    "path" varchar NOT NULL,
    "method" methods NOT NULL,
    "status" boolean NOT NULL DEFAULT true,
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "created_by" UUID NOT NULL REFERENCES "users" ("id"),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_by" UUID NOT NULL REFERENCES "users" ("id")
);

CREATE TABLE IF NOT EXISTS "user_permissions" (
    "id" UUID PRIMARY KEY NOT NULL,
    "user_id" UUID NOT NULL REFERENCES "users" ("id") ON DELETE CASCADE,
    "permission_id" UUID NOT NULL REFERENCES "permissions" ("id") ON DELETE CASCADE,
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "created_by" UUID NOT NULL REFERENCES "users" ("id"),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_by" UUID NOT NULL REFERENCES "users" ("id")
);

ALTER TABLE "user_permissions" ADD CONSTRAINT "user_permissions_unique" UNIQUE ("user_id", "permission_id");

CREATE TABLE IF NOT EXISTS "role_permissions" (
    "id" UUID PRIMARY KEY NOT NULL,
    "role_id" UUID NOT NULL REFERENCES "roles" ("id") ON DELETE CASCADE,
    "permission_id" UUID NOT NULL REFERENCES "permissions" ("id") ON DELETE CASCADE,
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "created_by" UUID NOT NULL REFERENCES "users" ("id"),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_by" UUID NOT NULL REFERENCES "users" ("id")
);

ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_unique" UNIQUE ("role_id", "permission_id");

CREATE TABLE IF NOT EXISTS "sessions" (
    "id" UUID PRIMARY KEY,
    "user_id" UUID  NOT NULL REFERENCES "users" ("id") ON DELETE CASCADE,
    "ip_address" varchar NOT NULL,
    "user_agent" varchar NOT NULL,
    "is_active" boolean NOT NULL,
    "expires_at" timestamp NOT NULL,
    "last_active_at" timestamp NOT NULL,
    "platform" varchar NOT NULL,
    "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "created_by" UUID NOT NULL REFERENCES "users" ("id"),
    "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
    "updated_by" UUID NOT NULL REFERENCES "users" ("id")
);

CREATE UNIQUE INDEX sessions_user_active_ux
    ON sessions(user_id)
    WHERE is_active = true;


CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY,
    table_name TEXT NOT NULL,
    row_pk TEXT NOT NULL,
    action TEXT NOT NULL CHECK (action IN (
    'INSERT','UPDATE','DELETE','SOFT_DELETE','RESTORE','LOGIN','LOGOUT')),
    who UUID NULL REFERENCES users(id),
    data JSONB NULL,
    created_at timestamp NOT NULL DEFAULT NOW()
    );

ALTER TABLE roles ADD COLUMN created_by UUID NOT NULL REFERENCES users ("id");
ALTER TABLE roles ADD COLUMN updated_by UUID NOT NULL REFERENCES users ("id");
