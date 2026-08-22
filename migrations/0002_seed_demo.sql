INSERT INTO research_projects (id, owner_id, name, visibility, version, updated_at, data)
VALUES (
    'prj_demo_oracle',
    'usr_demo_researcher',
    '殷墟卜辞释读计划',
    'team',
    1,
    '2026-08-22T08:00:00Z',
    '{"id":"prj_demo_oracle","name":"殷墟卜辞释读计划","description":"围绕字形、释读与可追溯证据的离线协作研究项目","owner_id":"usr_demo_researcher","member_ids":["usr_demo_researcher","usr_demo_expert","usr_demo_arbiter"],"visibility":"team","version":1,"created_at":"2026-08-22T08:00:00Z","updated_at":"2026-08-22T08:00:00Z"}'::jsonb
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO glyphs (id, project_id, canonical, script, era, version, updated_at, data)
VALUES (
    'gly_demo_zhen',
    'prj_demo_oracle',
    '貞',
    '甲骨文',
    '武丁时期',
    1,
    '2026-08-22T08:00:00Z',
    '{"id":"gly_demo_zhen","project_id":"prj_demo_oracle","canonical":"貞","script":"甲骨文","era":"武丁时期","description":"合集 6057 正所见卜辞字形","sources":[{"id":"src_demo_heji","title":"甲骨文合集","repository":"离线演示馆藏","shelfmark":"合集 6057 正","era":"武丁时期","page":"正面","reliability":"high","copyright":"研究引用需注明出处"}],"images":[],"anchors":[],"readings":[{"id":"rea_demo_zhen","text":"貞","gloss":"占问","reliability":"high","evidence_ids":["src_demo_heji"],"approved":true},{"id":"rea_demo_ding","text":"鼎","gloss":"旧释并列观点","reliability":"medium","evidence_ids":["src_demo_heji"],"approved":false}],"versions":[],"version":1,"created_at":"2026-08-22T08:00:00Z","updated_at":"2026-08-22T08:00:00Z"}'::jsonb
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO favorite_folders (id, owner_id, name, version, data)
VALUES (
    'fav_demo_core',
    'usr_demo_researcher',
    '核心释读',
    1,
    '{"id":"fav_demo_core","owner_id":"usr_demo_researcher","name":"核心释读","glyph_ids":["gly_demo_zhen"],"version":1}'::jsonb
)
ON CONFLICT (id) DO NOTHING;

