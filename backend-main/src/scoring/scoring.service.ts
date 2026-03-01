import { Injectable, Logger } from '@nestjs/common';
import { RedisService } from '../redis/redis.service';
import { SubmitAnswersDto } from './dto/submit-answers.dto';
import { randomUUID } from 'crypto';

export interface SubmissionResult {
  submissionId: string;
  status: string;
  message: string;
}

@Injectable()
export class ScoringService {
  private readonly logger = new Logger(ScoringService.name);
  private static readonly STREAM_KEY = 'scoring:requests';

  constructor(private readonly redisService: RedisService) {}

  async submitForScoring(dto: SubmitAnswersDto): Promise<SubmissionResult> {
    const submissionId = randomUUID();

    const payload = JSON.stringify({
      submissionId,
      examId: dto.examId,
      userId: dto.userId,
      answers: dto.answers,
      submittedAt: new Date().toISOString(),
    });

    this.logger.log(
      `Publishing scoring request: submissionId=${submissionId}, examId=${dto.examId}`,
    );

    await this.redisService.xadd(ScoringService.STREAM_KEY, '*', {
      payload,
    });

    this.logger.log(
      `Scoring request published to stream: ${ScoringService.STREAM_KEY}`,
    );

    return {
      submissionId,
      status: 'queued',
      message: 'Your answers have been submitted for scoring.',
    };
  }
}
