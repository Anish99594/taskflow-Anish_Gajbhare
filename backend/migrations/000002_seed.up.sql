INSERT INTO users (id, name, email, password, created_at)
VALUES (
    '11111111-1111-1111-1111-111111111111',
    'Test User',
    'test@example.com',
    '$2a$12$SqnmvKp/JrgWMGycMTaN4u5XxynGNclfMh4Q8mOc2XbbBzDj4uXK6',
    now()
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO projects (id, name, description, owner_id, created_at)
VALUES (
    '22222222-2222-2222-2222-222222222222',
    'Demo Project',
    'Seeded project for reviewers',
    '11111111-1111-1111-1111-111111111111',
    now()
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at)
VALUES
    (
        '33333333-3333-3333-3333-333333333331',
        'Draft spec',
        'Write TaskFlow requirements',
        'todo',
        'low',
        '22222222-2222-2222-2222-222222222222',
        NULL,
        '11111111-1111-1111-1111-111111111111',
        NULL,
        now(),
        now()
    ),
    (
        '33333333-3333-3333-3333-333333333332',
        'Implement API',
        'Go + PostgreSQL',
        'in_progress',
        'medium',
        '22222222-2222-2222-2222-222222222222',
        '11111111-1111-1111-1111-111111111111',
        '11111111-1111-1111-1111-111111111111',
        CURRENT_DATE + 7,
        now(),
        now()
    ),
    (
        '33333333-3333-3333-3333-333333333333',
        'Ship v1',
        'Docker compose + README',
        'done',
        'high',
        '22222222-2222-2222-2222-222222222222',
        NULL,
        '11111111-1111-1111-1111-111111111111',
        NULL,
        now(),
        now()
    )
ON CONFLICT (id) DO NOTHING;
