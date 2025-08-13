CREATE TYPE states AS ENUM ('new', 'completed', 'inprogress');
CREATE TABLE IF NOT EXISTS messages (message_id VARCHAR, chat_id VARCHAR, text VARCHAR, state states);
CREATE SEQUENCE id_reminder_sequence START 1;
CREATE TABLE IF NOT EXISTS reminders (id INTEGER DEFAULT nextval('id_reminder_sequence'), message_id VARCHAR, chat_id VARCHAR, ts BIGINT, is_cron BOOL, schedule VARCHAR);