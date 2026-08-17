<?php
declare(strict_types=1);

namespace App\Model\Entity;

use Cake\ORM\Entity;

/**
 * Help Observation Entity
 *
 * @property string $id
 * @property int $schema_version
 * @property string $workspace_id
 * @property string $source_event_id
 * @property string $source_message_key
 * @property string|null $context_key
 * @property string $source_event_type
 * @property string $conversation_type
 * @property string $beneficiary_slack_user_id
 * @property string $helper_slack_user_id
 * @property string $primary_signal
 * @property float $helpfulness_score
 * @property float $attribution_score
 * @property float $gratitude_score
 * @property float $resolution_score
 * @property float $sentiment_score
 * @property float $directness_score
 * @property string|null $primary_category
 * @property float|null $primary_category_score
 * @property array<string, mixed> $features
 * @property array<int, array{name: string, confidence: float}> $category_scores
 * @property string $analyzer_name
 * @property string $analyzer_version
 * @property \Cake\I18n\DateTime $occurred_at
 * @property \Cake\I18n\DateTime $expires_at
 * @property \Cake\I18n\DateTime|null $created
 * @property \Cake\I18n\DateTime|null $modified
 */
class HelpObservation extends Entity
{
    protected array $_accessible = [
        '*' => false,
    ];
}
