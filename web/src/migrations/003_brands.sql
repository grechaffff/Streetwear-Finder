CREATE TABLE IF NOT EXISTS brands (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(255) UNIQUE NOT NULL,
    aliases    TEXT[] NOT NULL DEFAULT '{}',
    category   VARCHAR(50) NOT NULL DEFAULT '',
    logo_url   VARCHAR(512) NOT NULL DEFAULT '',
    shop_links JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO brands (name, aliases, category) VALUES
    ('Supreme', '{}', 'streetwear'),
    ('Stüssy', '{Stussy}', 'streetwear'),
    ('Carhartt WIP', '{Carhartt}', 'streetwear'),
    ('Palace', '{}', 'streetwear'),
    ('BAPE', '{A Bathing Ape}', 'streetwear'),
    ('Off-White', '{}', 'luxury-street'),
    ('Essentials', '{Fear of God Essentials,FOG}', 'streetwear'),
    ('Nike', '{}', 'sport'),
    ('Adidas', '{}', 'sport'),
    ('New Balance', '{}', 'sport'),
    ('Jordan', '{Air Jordan}', 'sport'),
    ('Vans', '{}', 'skate'),
    ('Dickies', '{}', 'workwear'),
    ('The North Face', '{TNF}', 'outdoor'),
    ('Balenciaga', '{}', 'luxury'),
    ('Vetements', '{}', 'luxury-street'),
    ('Yeezy', '{Adidas Yeezy}', 'luxury-street')
ON CONFLICT (name) DO NOTHING;
