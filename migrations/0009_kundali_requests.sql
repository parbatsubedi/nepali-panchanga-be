-- What was typed for each birth chart asked for. The chart itself is not kept.
CREATE TABLE kundali_requests (
  id bigserial PRIMARY KEY,
  full_name text NOT NULL DEFAULT '',
  father_name text NOT NULL DEFAULT '',
  birth_place text NOT NULL DEFAULT '',
  birth_date date NOT NULL,
  birth_time text NOT NULL,
  latitude double precision NOT NULL,
  longitude double precision NOT NULL,
  timezone text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
