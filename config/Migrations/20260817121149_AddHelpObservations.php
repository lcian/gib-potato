<?php
declare(strict_types=1);

use Migrations\BaseMigration;

class AddHelpObservations extends BaseMigration
{
    /**
     * Up Method.
     *
     * @return void
     */
    public function up(): void
    {
        $this->table('help_observations', ['id' => false, 'primary_key' => ['id']])
            ->addColumn('id', 'uuid', [
                'default' => null,
                'limit' => null,
                'null' => false,
            ])
            ->addColumn('schema_version', 'integer', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('workspace_id', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => false,
            ])
            ->addColumn('source_event_id', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => false,
            ])
            ->addColumn('source_message_key', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => false,
            ])
            ->addColumn('context_key', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => true,
            ])
            ->addColumn('source_event_type', 'string', [
                'default' => null,
                'limit' => 50,
                'null' => false,
            ])
            ->addColumn('conversation_type', 'string', [
                'default' => null,
                'limit' => 50,
                'null' => false,
            ])
            ->addColumn('beneficiary_slack_user_id', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => false,
            ])
            ->addColumn('helper_slack_user_id', 'string', [
                'default' => null,
                'limit' => 255,
                'null' => false,
            ])
            ->addColumn('primary_signal', 'string', [
                'default' => null,
                'limit' => 100,
                'null' => false,
            ])
            ->addColumn('helpfulness_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('attribution_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('gratitude_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('resolution_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('sentiment_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('directness_score', 'float', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('primary_category', 'string', [
                'default' => null,
                'limit' => 100,
                'null' => true,
            ])
            ->addColumn('primary_category_score', 'float', [
                'default' => null,
                'null' => true,
            ])
            ->addColumn('features', 'json', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('category_scores', 'json', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('analyzer_name', 'string', [
                'default' => null,
                'limit' => 100,
                'null' => false,
            ])
            ->addColumn('analyzer_version', 'string', [
                'default' => null,
                'limit' => 50,
                'null' => false,
            ])
            ->addColumn('occurred_at', 'datetime', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('expires_at', 'datetime', [
                'default' => null,
                'null' => false,
            ])
            ->addColumn('created', 'datetime', [
                'default' => null,
                'null' => true,
            ])
            ->addColumn('modified', 'datetime', [
                'default' => null,
                'null' => true,
            ])
            ->addIndex(['expires_at'])
            ->addIndex(['beneficiary_slack_user_id', 'occurred_at'])
            ->addIndex(['helper_slack_user_id'])
            ->addIndex(['context_key'])
            ->addIndex(
                [
                    'workspace_id',
                    'source_message_key',
                    'beneficiary_slack_user_id',
                    'helper_slack_user_id',
                    'analyzer_name',
                    'analyzer_version',
                ],
                ['unique' => true, 'name' => 'help_observations_source_pair'],
            )
            ->create();
    }

    /**
     * Down Method.
     *
     * @return void
     */
    public function down(): void
    {
        $this->table('help_observations')->drop()->save();
    }
}
