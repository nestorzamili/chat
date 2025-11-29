CREATE TABLE IF NOT EXISTS conversations (
    conversation_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user1_id UUID NOT NULL,           
    user2_id UUID NOT NULL,           
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT unique_conversation_pair UNIQUE (user1_id, user2_id),
    
    CONSTRAINT no_self_conversation CHECK (user1_id != user2_id)
);

CREATE INDEX idx_conversations_user1 ON conversations(user1_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_conversations_user2 ON conversations(user2_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_conversations_users ON conversations(user1_id, user2_id) WHERE deleted_at IS NULL;
