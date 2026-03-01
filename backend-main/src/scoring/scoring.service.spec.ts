import { Test, TestingModule } from '@nestjs/testing';
import { ScoringService, SubmissionResult } from './scoring.service';
import { RedisService } from '../redis/redis.service';
import { SubmitAnswersDto } from './dto/submit-answers.dto';

describe('ScoringService', () => {
  let service: ScoringService;
  let redisService: jest.Mocked<RedisService>;

  const mockRedisService = {
    xadd: jest.fn(),
  };

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        ScoringService,
        {
          provide: RedisService,
          useValue: mockRedisService,
        },
      ],
    }).compile();

    service = module.get<ScoringService>(ScoringService);
    redisService = module.get(RedisService);

    jest.clearAllMocks();
  });

  it('should be defined', () => {
    expect(service).toBeDefined();
  });

  describe('submitForScoring', () => {
    const mockDto: SubmitAnswersDto = {
      examId: 'exam-001',
      userId: 'user-001',
      answers: [
        { questionId: 'q1', answer: 'pedagogical' },
        { questionId: 'q2', answer: 'real-time' },
        { questionId: 'q3', answer: 'retention' },
      ],
    };

    it('should publish answers to Redis Stream and return submission result', async () => {
      mockRedisService.xadd.mockResolvedValue('1234567890-0');

      const result: SubmissionResult =
        await service.submitForScoring(mockDto);

      expect(result).toBeDefined();
      expect(result.submissionId).toBeDefined();
      expect(result.status).toBe('queued');
      expect(result.message).toContain('submitted for scoring');

      expect(mockRedisService.xadd).toHaveBeenCalledTimes(1);
      expect(mockRedisService.xadd).toHaveBeenCalledWith(
        'scoring:requests',
        '*',
        expect.objectContaining({
          payload: expect.any(String),
        }),
      );
    });

    it('should include correct data in the Redis payload', async () => {
      mockRedisService.xadd.mockResolvedValue('1234567890-0');

      await service.submitForScoring(mockDto);

      const call = mockRedisService.xadd.mock.calls[0];
      const payload = JSON.parse(call[2].payload);

      expect(payload.examId).toBe('exam-001');
      expect(payload.userId).toBe('user-001');
      expect(payload.answers).toHaveLength(3);
      expect(payload.submittedAt).toBeDefined();
    });

    it('should throw when Redis fails', async () => {
      mockRedisService.xadd.mockRejectedValue(new Error('Redis connection failed'));

      await expect(service.submitForScoring(mockDto)).rejects.toThrow(
        'Redis connection failed',
      );
    });
  });
});
