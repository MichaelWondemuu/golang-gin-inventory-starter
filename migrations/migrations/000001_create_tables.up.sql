CREATE TABLE IF NOT EXISTS items (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
name TEXT NOT NULL,
description TEXT,
created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS item_variants (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
item_id UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
name TEXT NOT NULL,
sku TEXT UNIQUE,
price NUMERIC(10,2),
created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);


CREATE TABLE IF NOT EXISTS locations (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
name TEXT NOT NULL,
created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);


CREATE TABLE IF NOT EXISTS inventory (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
variant_id UUID NOT NULL REFERENCES item_variants(id) ON DELETE CASCADE,
location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
quantity INT DEFAULT 0,
reserved INT DEFAULT 0,
updated_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
UNIQUE (variant_id, location_id)
);


CREATE TABLE IF NOT EXISTS inventory_adjustments (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
variant_id UUID NOT NULL REFERENCES item_variants(id),
location_id UUID NOT NULL REFERENCES locations(id),
change INT NOT NULL,
reason TEXT NOT NULL,
meta JSONB,
created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);