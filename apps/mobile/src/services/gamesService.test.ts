import { ApiClient } from './apiClient';
import { GamesService, parsePlayForFunLaunch } from './gamesService';

afterEach(() => jest.restoreAllMocks());

describe('PlayforFun launches', () => {
  it.each(['ludo', 'space-race_2', 'space-race-2027'])('accepts the vendor game path %s', game => {
    expect(parsePlayForFunLaunch(`https://playforfun.in/play/${game}?tenant=maxxpixels`)).toEqual({ game });
  });

  it('accepts the full vendor arena', () => {
    expect(parsePlayForFunLaunch('https://playforfun.in/arena?tenant=maxxpixels')).toEqual({});
  });

  it.each([
    'https://playforfun.in.example.com/play/chess',
    'http://playforfun.in/play/chess',
    'https://playforfun.in/play/chess%2Fother',
    'https://playforfun.in/play/chess/other',
    'https://playforfun.in/account',
  ])('rejects an unsupported launch address %s', url => {
    expect(parsePlayForFunLaunch(url)).toBeNull();
  });
});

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
