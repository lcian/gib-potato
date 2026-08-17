<?php
declare(strict_types=1);

namespace App\Test\TestCase\Controller;

use App\Test\TestCase\FactoryTrait;
use Cake\TestSuite\IntegrationTestTrait;
use Cake\TestSuite\TestCase;

/**
 * App\Controller\EventsController Test Case
 */
class EventsControllerTest extends TestCase
{
    use FactoryTrait;
    use IntegrationTestTrait;

    /**
     * Fixtures
     *
     * @var array<string>
     */
    protected array $fixtures = [
        'app.HelpObservations',
        'app.Messages',
        'app.Users',
        'app.Vouchers',
    ];

    public function setUp(): void
    {
        $this->requestAsJson();
        $this->usePotalToken();

        parent::setUp();
    }

    public function testTypeMessage(): void
    {
        $this->mockSlackClientPostMessage();

        $this->post('/events', json_encode([
            'type' => 'message',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U2222',
            ],
            'channel' => 'C1111',
            'text' => '<@U2222> :potato:',
            'reaction' => 'potato',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');

        $messages = $this->fetchTable('Messages')
            ->find()
            ->all();

        $this->assertSame(1, $messages->count());
        $this->assertSame('00000000-0000-0000-0000-000000000001', $messages->first()->sender_user_id);
        $this->assertSame('00000000-0000-0000-0000-000000000002', $messages->first()->receiver_user_id);
        $this->assertSame(1, $messages->first()->amount);
    }

    public function testTypeDirectMessage(): void
    {
        $this->mockSlackClientPostMessage();

        $this->post('/events', json_encode([
            'type' => 'direct_message',
            'sender' => 'U1111',
            'channel' => 'D1111',
            'text' => 'potato',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');
    }

    public function testTypeReactionAdded(): void
    {
        $this->mockSlackClientPostMessage();

        $this->post('/events', json_encode([
            'type' => 'reaction_added',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U2222',
            ],
            'channel' => 'C1111',
            'text' => '<@U2222> :potato:',
            'reaction' => 'potato',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');

        $messages = $this->fetchTable('Messages')
            ->find()
            ->all();

        $this->assertSame(1, $messages->count());
        $this->assertSame('00000000-0000-0000-0000-000000000001', $messages->first()->sender_user_id);
        $this->assertSame('00000000-0000-0000-0000-000000000002', $messages->first()->receiver_user_id);
        $this->assertSame(1, $messages->first()->amount);
    }

    public function testTypeReactionAddedVoucher(): void
    {
        $this->mockSlackClientPostMessage();

        $this->post('/events', json_encode([
            'type' => 'reaction_added',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U2222',
            ],
            'channel' => 'C1111',
            'text' => '<@U2222> hello',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');

        $vouchers = $this->fetchTable('Vouchers')
            ->find()
            ->all();

        $this->assertSame(1, $vouchers->count());
        $this->assertSame('00000000-0000-0000-0000-000000000001', $vouchers->first()->sender_user_id);
        $this->assertSame('00000000-0000-0000-0000-000000000002', $vouchers->first()->receiver_user_id);
        $this->assertSame('pending', $vouchers->first()->status);
        $this->assertSame('C1111', $vouchers->first()->channel);
        $this->assertSame('1672531200', $vouchers->first()->timestamp);
        $this->assertSame('https://example.com/permalink', $vouchers->first()->permalink);

        $messages = $this->fetchTable('Messages')
            ->find()
            ->all();

        $this->assertSame(0, $messages->count());
    }

    public function testTypeReactionAddedVoucherDoesNotCreateMessageRecord(): void
    {
        $this->mockSlackClientPostMessage();

        $this->post('/events', json_encode([
            'type' => 'reaction_added',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U2222',
            ],
            'channel' => 'C1111',
            'text' => '<@U2222> hello',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();

        $messages = $this->fetchTable('Messages')->find()->all();
        $this->assertSame(0, $messages->count());
    }

    public function testTypeReactionAddedVoucherToSelf(): void
    {
        $this->mockSlackClientPostMessage();
        $this->mockSlackClientPostEphemeral();

        $this->post('/events', json_encode([
            'type' => 'reaction_added',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U1111',
            ],
            'channel' => 'C1111',
            'text' => '<@U1111> hello',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();

        $vouchers = $this->fetchTable('Vouchers')->find()->all();
        $this->assertSame(0, $vouchers->count());
    }

    public function testTypeReactionAddedVoucherDailyLimit(): void
    {
        $this->mockSlackClientPostMessage();
        $this->mockSlackClientPostEphemeral();

        $vouchersTable = $this->fetchTable('Vouchers');
        for ($i = 0; $i < 5; $i++) {
            $voucher = $vouchersTable->newEntity([
                'sender_user_id' => '00000000-0000-0000-0000-000000000001',
                'receiver_user_id' => '00000000-0000-0000-0000-000000000002',
                'channel' => 'C1111',
                'timestamp' => '1672531200',
                'permalink' => 'https://example.com/permalink',
                'status' => 'pending',
            ], ['accessibleFields' => ['*' => true]]);
            $vouchersTable->saveOrFail($voucher);
        }

        $this->post('/events', json_encode([
            'type' => 'reaction_added',
            'amount' => 1,
            'sender' => 'U1111',
            'receivers' => [
                'U2222',
            ],
            'channel' => 'C1111',
            'text' => '<@U2222> hello',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
        ]));

        $this->assertResponseOk();

        $vouchers = $vouchersTable->find()->all();
        $this->assertSame(5, $vouchers->count());
    }

    public function testTypeReactionRemovedVoucher(): void
    {
        $vouchersTable = $this->fetchTable('Vouchers');
        $voucher = $vouchersTable->newEntity([
            'sender_user_id' => '00000000-0000-0000-0000-000000000001',
            'receiver_user_id' => '00000000-0000-0000-0000-000000000002',
            'channel' => 'C1111',
            'timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
            'status' => 'pending',
        ], ['accessibleFields' => ['*' => true]]);
        $vouchersTable->saveOrFail($voucher);

        $this->post('/events', json_encode([
            'type' => 'reaction_removed',
            'sender' => 'U1111',
            'channel' => 'C1111',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');

        $vouchers = $vouchersTable->find()->all();
        $this->assertSame(0, $vouchers->count());
    }

    public function testTypeReactionRemovedVoucherDoesNotDeleteRedeemed(): void
    {
        $vouchersTable = $this->fetchTable('Vouchers');
        $voucher = $vouchersTable->newEntity([
            'sender_user_id' => '00000000-0000-0000-0000-000000000001',
            'receiver_user_id' => '00000000-0000-0000-0000-000000000002',
            'channel' => 'C1111',
            'timestamp' => '1672531200',
            'permalink' => 'https://example.com/permalink',
            'status' => 'redeemed',
        ], ['accessibleFields' => ['*' => true]]);
        $vouchersTable->saveOrFail($voucher);

        $this->post('/events', json_encode([
            'type' => 'reaction_removed',
            'sender' => 'U1111',
            'channel' => 'C1111',
            'reaction' => ':admission_tickets:',
            'timestamp' => '1672531200',
            'event_timestamp' => '1672531200',
        ]));

        $this->assertResponseOk();

        $vouchers = $vouchersTable->find()->all();
        $this->assertSame(1, $vouchers->count());
        $this->assertSame('redeemed', $vouchers->first()->status);
    }

    public function testTypeHelpObservationStoresDerivedSignalsWithoutMessageText(): void
    {
        $payload = [
            'type' => 'help_observation',
            'schema_version' => 1,
            'operation' => 'upsert',
            'source' => [
                'workspace_id' => 'T1111',
                'event_id' => 'Ev1111',
                'message_key' => 'hmac:message',
                'context_key' => 'hmac:thread',
                'event_type' => 'message',
                'conversation_type' => 'public_channel',
                'occurred_at' => '2026-08-17T10:00:00Z',
            ],
            'analyzer' => [
                'name' => 'helpfulness',
                'version' => '1.0.0',
            ],
            'observations' => [
                [
                    'beneficiary_slack_user_id' => 'U1111',
                    'helper_slack_user_id' => 'U2222',
                    'primary_signal' => 'resolution_confirmation',
                    'scores' => [
                        'helpfulness' => 0.93,
                        'attribution' => 0.98,
                        'gratitude' => 0.78,
                        'resolution' => 0.91,
                        'sentiment' => 0.64,
                        'directness' => 1.0,
                    ],
                    'features' => [
                        'direct_mention' => true,
                        'beneficiary_confirmed_resolution' => true,
                    ],
                    'categories' => [
                        [
                            'name' => 'debugging',
                            'confidence' => 0.88,
                        ],
                    ],
                ],
            ],
        ];

        $this->post('/events', json_encode($payload));

        $this->assertResponseOk();
        $observations = $this->fetchTable('HelpObservations')->find()->all();
        $this->assertSame(1, $observations->count());

        $observation = $observations->first();
        $this->assertSame('U1111', $observation->beneficiary_slack_user_id);
        $this->assertSame('U2222', $observation->helper_slack_user_id);
        $this->assertSame('resolution_confirmation', $observation->primary_signal);
        $this->assertSame('debugging', $observation->primary_category);
        $this->assertSame(['direct_mention' => true, 'beneficiary_confirmed_resolution' => true], $observation->features);
        $this->assertSame('2026-08-19 10:00:00', $observation->expires_at->format('Y-m-d H:i:s'));
        $this->assertArrayNotHasKey('text', $observation->toArray());
    }

    public function testTypeHelpObservationIsIdempotent(): void
    {
        $payload = [
            'type' => 'help_observation',
            'schema_version' => 1,
            'operation' => 'upsert',
            'source' => [
                'workspace_id' => 'T1111',
                'event_id' => 'Ev1111',
                'message_key' => 'hmac:message',
                'event_type' => 'message',
                'conversation_type' => 'public_channel',
                'occurred_at' => '2026-08-17T10:00:00Z',
            ],
            'analyzer' => [
                'name' => 'helpfulness',
                'version' => '1.0.0',
            ],
            'observations' => [
                [
                    'beneficiary_slack_user_id' => 'U1111',
                    'helper_slack_user_id' => 'U2222',
                    'primary_signal' => 'explicit_gratitude',
                    'scores' => [
                        'helpfulness' => 0.9,
                        'attribution' => 1.0,
                        'gratitude' => 1.0,
                        'resolution' => 0.5,
                        'sentiment' => 0.8,
                        'directness' => 1.0,
                    ],
                    'features' => [],
                    'categories' => [],
                ],
            ],
        ];

        $body = json_encode($payload);
        $this->post('/events', $body);
        $this->assertResponseOk();
        $this->requestAsJson();
        $this->usePotalToken();
        $this->post('/events', $body);
        $this->assertResponseOk();

        $this->assertSame(1, $this->fetchTable('HelpObservations')->find()->all()->count());
    }

    public function testTypeAppMentionEvent(): void
    {
        $this->post('/events', json_encode([
            'type' => 'app_mention',
            'sender' => 'U1111',
            'channel' => 'C1111',
            'text' => '<@U3333> Hey!',
            'event_timestamp' => '1672531200',
            'bot_id' => 'B1111',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');
    }

    public function testTypeAppHomeOpened(): void
    {
        $this->mockSlackClientPublishView();

        $this->post('/events', json_encode([
            'type' => 'app_home_opened',
            'user' => 'U1111',
            'tab' => 'home',
            'event_timestamp' => '1672531200',
        ]));

        $this->assertResponseOk();
        $this->assertHeader('Content-Type', 'application/json');
    }
}
