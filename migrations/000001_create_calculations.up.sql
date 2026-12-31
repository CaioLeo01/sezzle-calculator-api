CREATE TABLE calculations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    operation VARCHAR(16) NOT NULL CHECK (operation IN ('add', 'subtract', 'multiply', 'divide', 'power', 'sqrt', 'percentage')),
    operands JSONB NOT NULL CHECK (jsonb_typeof(operands) = 'array'),
    result DOUBLE PRECISION NOT NULL CHECK (result NOT IN ('NaN'::double precision, 'Infinity'::double precision, '-Infinity'::double precision)),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX calculations_created_at_id_desc_idx ON calculations (created_at DESC, id DESC);
