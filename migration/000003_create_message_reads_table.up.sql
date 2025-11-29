CREATE TABLE IF NOT EXISTS message_reads (
    message_read_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id UUID NOT NULL REFERENCES messages(message_id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    read_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    CONSTRAINT unique_message_read UNIQUE (message_id, user_id)
);

CREATE INDEX idx_message_reads_user ON message_reads(user_id, read_at DESC);
CREATE INDEX idx_message_reads_message ON message_reads(message_id);
