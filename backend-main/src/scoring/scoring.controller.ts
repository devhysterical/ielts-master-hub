import { Controller, Post, Body, HttpCode, HttpStatus } from '@nestjs/common';
import { ScoringService, SubmissionResult } from './scoring.service';
import { SubmitAnswersDto } from './dto/submit-answers.dto';

@Controller('api/scoring')
export class ScoringController {
  constructor(private readonly scoringService: ScoringService) {}

  @Post('submit')
  @HttpCode(HttpStatus.ACCEPTED)
  async submitAnswers(
    @Body() submitAnswersDto: SubmitAnswersDto,
  ): Promise<SubmissionResult> {
    return this.scoringService.submitForScoring(submitAnswersDto);
  }
}
