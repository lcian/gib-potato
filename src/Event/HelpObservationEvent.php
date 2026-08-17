<?php
declare(strict_types=1);

namespace App\Event;

use Cake\I18n\DateTime;
use InvalidArgumentException;

class HelpObservationEvent extends AbstractEvent
{
    private const int RETENTION_HOURS = 48;

    private int $schemaVersion;
    private string $operation;

    /**
     * @var array<string, mixed>
     */
    private array $source;

    /**
     * @var array<string, mixed>
     */
    private array $analyzer;

    /**
     * @var array<int, array<string, mixed>>
     */
    private array $observations;

    /**
     * @param array<string, mixed> $event Event data.
     */
    public function __construct(array $event)
    {
        parent::__construct();

        $this->type = self::TYPE_HELP_OBSERVATION;
        $this->schemaVersion = (int)($event['schema_version'] ?? 0);
        $this->operation = (string)($event['operation'] ?? 'upsert');
        $this->source = $this->requireArray($event, 'source');
        $this->analyzer = $this->requireArray($event, 'analyzer');
        $this->observations = $this->requireArray($event, 'observations');
        $this->eventTimestamp = (string)($this->source['occurred_at'] ?? '');

        if ($this->schemaVersion !== 1) {
            throw new InvalidArgumentException('Unsupported help observation schema version');
        }
        if ($this->operation !== 'upsert') {
            throw new InvalidArgumentException('Unsupported help observation operation');
        }
    }

    /**
     * @inheritDoc
     */
    public function process(): void
    {
        $occurredAt = new DateTime($this->requiredSourceString('occurred_at'));
        $expiresAt = $occurredAt->addHours(self::RETENTION_HOURS);
        $helpObservationsTable = $this->fetchTable('HelpObservations');
        $sourceIdentity = [
            'workspace_id' => $this->requiredSourceString('workspace_id'),
            'source_event_id' => $this->requiredSourceString('event_id'),
        ];

        if ($helpObservationsTable->find()->where($sourceIdentity)->count() > 0) {
            return;
        }

        $entities = [];
        foreach ($this->observations as $observation) {
            if (!is_array($observation)) {
                throw new InvalidArgumentException('Help observation must be an object');
            }

            $beneficiary = $this->requiredString($observation, 'beneficiary_slack_user_id');
            $helper = $this->requiredString($observation, 'helper_slack_user_id');
            if ($beneficiary === $helper) {
                continue;
            }

            $scores = $this->requireArray($observation, 'scores');
            $features = $this->requireArray($observation, 'features');
            $categories = $this->requireArray($observation, 'categories');
            $primaryCategory = $categories[0] ?? null;
            if ($primaryCategory !== null && !is_array($primaryCategory)) {
                throw new InvalidArgumentException('Help observation category must be an object');
            }

            $identity = [
                'workspace_id' => $this->requiredSourceString('workspace_id'),
                'source_message_key' => $this->requiredSourceString('message_key'),
                'beneficiary_slack_user_id' => $beneficiary,
                'helper_slack_user_id' => $helper,
                'analyzer_name' => $this->requiredAnalyzerString('name'),
                'analyzer_version' => $this->requiredAnalyzerString('version'),
            ];

            $entity = $helpObservationsTable->newEntity([
                ...$identity,
                ...$sourceIdentity,
                'schema_version' => $this->schemaVersion,
                'context_key' => $this->optionalSourceString('context_key'),
                'source_event_type' => $this->requiredSourceString('event_type'),
                'conversation_type' => $this->requiredSourceString('conversation_type'),
                'primary_signal' => $this->requiredString($observation, 'primary_signal'),
                'helpfulness_score' => $this->requiredScore($scores, 'helpfulness'),
                'attribution_score' => $this->requiredScore($scores, 'attribution'),
                'gratitude_score' => $this->requiredScore($scores, 'gratitude'),
                'resolution_score' => $this->requiredScore($scores, 'resolution'),
                'sentiment_score' => $this->requiredScore($scores, 'sentiment', -1),
                'directness_score' => $this->requiredScore($scores, 'directness'),
                'primary_category' => $primaryCategory !== null
                    ? $this->requiredString($primaryCategory, 'name')
                    : null,
                'primary_category_score' => $primaryCategory !== null
                    ? $this->requiredScore($primaryCategory, 'confidence')
                    : null,
                'features' => $features,
                'category_scores' => $categories,
                'occurred_at' => $occurredAt,
                'expires_at' => $expiresAt,
            ], [
                'accessibleFields' => [
                    '*' => true,
                ],
            ]);

            $entities[] = $entity;
        }

        if ($entities !== []) {
            $helpObservationsTable->saveManyOrFail($entities);
        }
    }

    /**
     * @param array<string, mixed> $data Data containing the required field.
     * @return array
     */
    private function requireArray(array $data, string $field): array
    {
        $value = $data[$field] ?? null;
        if (!is_array($value)) {
            throw new InvalidArgumentException(sprintf('Help observation field "%s" must be an array', $field));
        }

        return $value;
    }

    /**
     * @param array<string, mixed> $data Data containing the required field.
     */
    private function requiredString(array $data, string $field): string
    {
        $value = $data[$field] ?? null;
        if (!is_string($value) || $value === '') {
            throw new InvalidArgumentException(sprintf('Help observation field "%s" must be a string', $field));
        }

        return $value;
    }

    /**
     * @param string $field Source field name.
     * @return string
     */
    private function requiredSourceString(string $field): string
    {
        return $this->requiredString($this->source, $field);
    }

    /**
     * @param string $field Source field name.
     * @return string|null
     */
    private function optionalSourceString(string $field): ?string
    {
        $value = $this->source[$field] ?? null;
        if ($value === null || $value === '') {
            return null;
        }
        if (!is_string($value)) {
            throw new InvalidArgumentException(sprintf('Help observation source field "%s" must be a string', $field));
        }

        return $value;
    }

    /**
     * @param string $field Analyzer field name.
     * @return string
     */
    private function requiredAnalyzerString(string $field): string
    {
        return $this->requiredString($this->analyzer, $field);
    }

    /**
     * @param array<string, mixed> $scores Scores containing the required field.
     */
    private function requiredScore(array $scores, string $field, float $minimum = 0): float
    {
        $value = $scores[$field] ?? null;
        if (!is_int($value) && !is_float($value)) {
            throw new InvalidArgumentException(sprintf('Help observation score "%s" must be numeric', $field));
        }

        $value = (float)$value;
        if ($value < $minimum || $value > 1) {
            throw new InvalidArgumentException(sprintf('Help observation score "%s" is out of range', $field));
        }

        return $value;
    }
}
