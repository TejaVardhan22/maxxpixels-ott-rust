import { ApiClient } from './apiClient';
import { GamesService } from './gamesService';

afterEach(() => jest.restoreAllMocks());

describe('GamesService.getGamer', () => {
  it.each([275, 0])('reads a Go Games wallet with %i coins', async (coins) => {
    const player = { gamerUid: 'MPXGTEST', coins };
    const gameStats = [{ game: 'chess' }];
    const recentTransactions = [{ coins: 275 }];
    const getApi = jest.spyOn(ApiClient, 'getApi').mockResolvedValue({
      player,
      gameStats,
      recentTransactions,
    });

    await expect(GamesService.getGamer()).resolves.toEqual({
      ...player,
      stats: gameStats,
      recentTransactions,
    });
    expect(getApi).toHaveBeenCalledWith('games/playforfun/me');
  });

  it('keeps the legacy flat wallet response', async () => {
    const wallet = { gamerUid: 'MPXGTEST', coins: 275, stats: [] };
    jest.spyOn(ApiClient, 'getApi').mockResolvedValue(wallet);

    await expect(GamesService.getGamer()).resolves.toEqual(wallet);
  });
});
