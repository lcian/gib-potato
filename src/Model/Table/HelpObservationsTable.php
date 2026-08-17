<?php
declare(strict_types=1);

namespace App\Model\Table;

use Cake\ORM\Table;
use Cake\Validation\Validator;

/**
 * Help Observations Model
 *
 * @method \App\Model\Entity\HelpObservation newEmptyEntity()
 * @method \App\Model\Entity\HelpObservation newEntity(array $data, array $options = [])
 * @method \App\Model\Entity\HelpObservation[] newEntities(array $data, array $options = [])
 * @method \App\Model\Entity\HelpObservation|false save(\Cake\Datasource\EntityInterface $entity, $options = [])
 * @method \App\Model\Entity\HelpObservation saveOrFail(\Cake\Datasource\EntityInterface $entity, $options = [])
 * @method \App\Model\Entity\HelpObservation[]|\Cake\Datasource\ResultSetInterface saveManyOrFail(iterable $entities, $options = [])
 * @mixin \Cake\ORM\Behavior\TimestampBehavior
 */
class HelpObservationsTable extends Table
{
    /**
     * @param array $config The configuration for the Table.
     * @return void
     */
    public function initialize(array $config): void
    {
        parent::initialize($config);

        $this->setTable('help_observations');
        $this->setDisplayField('id');
        $this->setPrimaryKey('id');

        $this->addBehavior('Timestamp');

        $this->getSchema()->setColumnType('features', 'json');
        $this->getSchema()->setColumnType('category_scores', 'json');
    }

    /**
     * @param \Cake\Validation\Validator $validator Validator instance.
     * @return \Cake\Validation\Validator
     */
    public function validationDefault(Validator $validator): Validator
    {
        $validator
            ->integer('schema_version')
            ->greaterThanOrEqual('schema_version', 1)
            ->requirePresence('schema_version', 'create')
            ->notEmptyString('schema_version');

        foreach (
            [
            'workspace_id',
            'source_event_id',
            'source_message_key',
            'source_event_type',
            'conversation_type',
            'beneficiary_slack_user_id',
            'helper_slack_user_id',
            'primary_signal',
            'analyzer_name',
            'analyzer_version',
            ] as $field
        ) {
            $validator
                ->scalar($field)
                ->maxLength($field, 255)
                ->requirePresence($field, 'create')
                ->notEmptyString($field);
        }

        $validator
            ->scalar('context_key')
            ->maxLength('context_key', 255)
            ->allowEmptyString('context_key');

        foreach (
            [
            'helpfulness_score',
            'attribution_score',
            'gratitude_score',
            'resolution_score',
            'directness_score',
            ] as $field
        ) {
            $validator
                ->numeric($field)
                ->greaterThanOrEqual($field, 0)
                ->lessThanOrEqual($field, 1)
                ->requirePresence($field, 'create');
        }

        $validator
            ->numeric('sentiment_score')
            ->greaterThanOrEqual('sentiment_score', -1)
            ->lessThanOrEqual('sentiment_score', 1)
            ->requirePresence('sentiment_score', 'create');

        $validator
            ->scalar('primary_category')
            ->maxLength('primary_category', 100)
            ->allowEmptyString('primary_category');

        $validator
            ->numeric('primary_category_score')
            ->greaterThanOrEqual('primary_category_score', 0)
            ->lessThanOrEqual('primary_category_score', 1)
            ->allowEmptyString('primary_category_score');

        $validator
            ->array('features')
            ->requirePresence('features', 'create');

        $validator
            ->array('category_scores')
            ->requirePresence('category_scores', 'create');

        $validator
            ->dateTime('occurred_at')
            ->requirePresence('occurred_at', 'create')
            ->notEmptyDateTime('occurred_at');

        $validator
            ->dateTime('expires_at')
            ->requirePresence('expires_at', 'create')
            ->notEmptyDateTime('expires_at');

        return $validator;
    }
}
