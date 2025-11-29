CREATE TABLE IF NOT EXISTS conversations (
    conversation_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    participant1_id UUID NOT NULL REFERENCES users(id),
    participant2_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT unique_conversation_pair UNIQUE (LEAST(participant1_id, participant2_id), GREATEST(participant1_id, participant2_id)),
    
    CONSTRAINT no_self_conversation CHECK (participant1_id != participant2_id)
);

CREATE INDEX idx_conversations_participant1 ON conversations(participant1_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_conversations_participant2 ON conversations(participant2_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_conversations_participants ON conversations(participant1_id, participant2_id) WHERE deleted_at IS NULL;
