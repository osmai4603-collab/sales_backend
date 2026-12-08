ALTER TABLE credit_notes
    ADD COLUMN IF NOT EXISTS discount_total numeric(18,4) NOT NULL DEFAULT 0;

ALTER TABLE debit_notes
    ADD COLUMN IF NOT EXISTS discount_total numeric(18,4) NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS credit_note_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_note_id uuid NOT NULL REFERENCES credit_notes(id) ON DELETE CASCADE,
    invoice_line_id uuid NOT NULL REFERENCES sales_invoice_lines(id),
    quantity numeric(18,4) NOT NULL CHECK (quantity > 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    discount numeric(18,4) NOT NULL DEFAULT 0 CHECK (discount >= 0),
    tax numeric(18,4) NOT NULL DEFAULT 0 CHECK (tax >= 0),
    net_amount numeric(18,4) NOT NULL CHECK (net_amount >= 0),
    UNIQUE (credit_note_id, invoice_line_id)
);

CREATE TABLE IF NOT EXISTS debit_note_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    debit_note_id uuid NOT NULL REFERENCES debit_notes(id) ON DELETE CASCADE,
    invoice_line_id uuid NOT NULL REFERENCES sales_invoice_lines(id),
    quantity numeric(18,4) NOT NULL CHECK (quantity > 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    discount numeric(18,4) NOT NULL DEFAULT 0 CHECK (discount >= 0),
    tax numeric(18,4) NOT NULL DEFAULT 0 CHECK (tax >= 0),
    net_amount numeric(18,4) NOT NULL CHECK (net_amount >= 0),
    UNIQUE (debit_note_id, invoice_line_id)
);

CREATE INDEX IF NOT EXISTS idx_credit_note_lines_invoice
    ON credit_note_lines (invoice_line_id);
CREATE INDEX IF NOT EXISTS idx_debit_note_lines_invoice
    ON debit_note_lines (invoice_line_id);
