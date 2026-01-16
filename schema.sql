CREATE TABLE IF NOT EXISTS engines_bmw (
                                    id integer NOT NULL,
                                    model text,
                                    body_full text,
                                    body_short text,
                                    type_body text,
                                    modification text,
                                    identification text,
                                    engine_type text,
                                    type_body2 text,
                                    type_fuel text,
                                    engine_code text,
                                    engine_code_full text,
                                    power text,
                                    engine_capacity text,
                                    years text
);

CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       username VARCHAR(255) UNIQUE NOT NULL,
                       password TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_site_name (
                                                  id SERIAL PRIMARY KEY,
                                                  site_name VARCHAR(255) UNIQUE NOT NULL,
                                                  headless BOOLEAN DEFAULT false
);

CREATE TABLE IF NOT EXISTS settings_brands (
                                                  id SERIAL PRIMARY KEY,
                                                  brand VARCHAR(255) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_request_period (
                                                       id SERIAL PRIMARY KEY,
                                                       site_name_id INT REFERENCES settings_site_name(id) ON DELETE CASCADE,
                                                       "from" TEXT,
                                                       "to" TEXT
);

CREATE TABLE IF NOT EXISTS settings_site_request (
                                                     id SERIAL PRIMARY KEY,
                                                     site_name_id INT REFERENCES settings_site_name(id) ON DELETE CASCADE,
                                                     name VARCHAR(255) NOT NULL,
                                                     value TEXT NOT NULL,
                                                     depth INT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_patterns (
                                                 id SERIAL PRIMARY KEY,
                                                 site_name_id INT REFERENCES settings_site_name(id) ON DELETE CASCADE,
                                                 name VARCHAR(255) NOT NULL,
                                                 value TEXT NOT NULL,
                                                 depth INT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_command_marker_extract (
                                                               id SERIAL PRIMARY KEY,
                                                               pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                               order_index_id INT NOT NULL ,
                                                               trigger TEXT NOT NULL,
                                                               start TEXT NOT NULL,
                                                               ending TEXT NOT NULL,
                                                               depth INT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_command_parsing_rules (
                                                              id SERIAL PRIMARY KEY,
                                                              pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                              order_index_id INT NOT NULL,
                                                              trigger TEXT NOT NULL,
                                                              depth INT NOT NULL,
                                                              jsonB JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_command_filtering_options (
                                                                  id SERIAL PRIMARY KEY,
                                                                  pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                                  order_index_id INT NOT NULL,
                                                                  trigger TEXT NOT NULL,
                                                                  value TEXT NOT NULL,
                                                                  depth INT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings_command_generate_requests (
                                                                  id SERIAL PRIMARY KEY,
                                                                  pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                                  order_index_id INT NOT NULL,
                                                                  trigger_value TEXT,
                                                                  depth int,
                                                                  quantity INT DEFAULT 0,
                                                                  link_order TEXT,
                                                                  link_struct TEXT,
                                                                  trigger_browser TEXT,
                                                                  trigger_url TEXT
);

CREATE TABLE IF NOT EXISTS settings_command_return_value (
                                                                  id SERIAL PRIMARY KEY,
                                                                  pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                                  order_index_id INT NOT NULL,
                                                                  value TEXT
);

CREATE TABLE IF NOT EXISTS commands_pattern (
                                                id SERIAL PRIMARY KEY,
                                                pattern_name_id INT NOT NULL REFERENCES settings_patterns(id) ON DELETE CASCADE,
                                                commands_id INT NOT NULL,
                                                order_index INT NOT NULL
);


CREATE TABLE commands (
                          id SERIAL PRIMARY KEY,
                          name VARCHAR(255) UNIQUE NOT NULL,
                          label VARCHAR(255) NOT NULL,
                          for_table_name VARCHAR(255) NOT NULL
);
