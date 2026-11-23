CREATE TABLE users (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 display_name TEXT NOT NULL,
 email TEXT,
 avatar_url TEXT,
 status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'pending_deletion', 'disabled')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE user_oauth_accounts (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 provider TEXT NOT NULL CHECK (provider IN ('google', 'line')),
 provider_subject TEXT NOT NULL,
 provider_email TEXT,
 email_verified BOOLEAN,
 display_name TEXT,
 avatar_url TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (provider, provider_subject),
 UNIQUE (user_id, provider)
);
CREATE TABLE user_settings (
 user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 currency VARCHAR(3) NOT NULL DEFAULT 'THB' CHECK (currency ~ '^[A-Z]{3}$'),
 timezone TEXT NOT NULL DEFAULT 'Asia/Bangkok',
 language TEXT NOT NULL DEFAULT 'en',
 date_format TEXT NOT NULL DEFAULT 'DD/MM/YYYY'
);
CREATE TABLE categories (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID REFERENCES users(id) ON DELETE CASCADE,
 parent_id UUID REFERENCES categories(id) ON DELETE RESTRICT,
 name TEXT NOT NULL,
 icon TEXT NOT NULL DEFAULT 'tag',
 color TEXT NOT NULL DEFAULT '#277B59',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (parent_id IS NULL OR parent_id <> id)
);
CREATE INDEX categories_user_idx ON categories(user_id);
CREATE TABLE expenses (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
 amount NUMERIC(20,4) NOT NULL CHECK (amount > 0),
 currency VARCHAR(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
 description TEXT NOT NULL,
 expense_date TIMESTAMPTZ NOT NULL,
 notes TEXT NOT NULL DEFAULT '',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX expenses_user_date_idx ON expenses(user_id, expense_date DESC);
CREATE INDEX expenses_user_category_idx ON expenses(user_id, category_id);
CREATE TABLE refresh_token_sessions (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 token_hash TEXT NOT NULL UNIQUE,
 expires_at TIMESTAMPTZ NOT NULL,
 revoked_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_sessions_user_idx ON refresh_token_sessions(user_id);
CREATE TABLE user_platform_accounts (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 platform TEXT NOT NULL,
 platform_user_id TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (platform, platform_user_id)
);
CREATE INDEX platform_accounts_user_idx ON user_platform_accounts(user_id);
CREATE TABLE webhook_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 platform TEXT NOT NULL,
 event_id TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 processed_at TIMESTAMPTZ,
 UNIQUE (platform, event_id)
);
INSERT INTO categories (name, icon, color) VALUES
 ('Food', 'utensils', '#F59E0B'),
 ('Transport', 'car', '#3B82F6'),
 ('Shopping', 'shopping-bag', '#A855F7'),
 ('Bills', 'receipt', '#EF4444'),
 ('Other', 'tag', '#64748B');
