import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { MAIN_TYPE_IDS } from '../constants/catalogConstants';
import { MainTypeRails } from './MainTypeRails';

jest.mock('./ContentRail', () => ({
  ContentRail: () => null,
  RailVariant: { standard: 'standard', ranked: 'ranked' },
}));

test('opens a language rail as its own list without changing the home filters', async () => {
  const teluguMovies = [{ id: 1, name: 'Telugu Movie', originalLanguageCode: 'te', typeId: 1, videoType: 1 }];
  const hindiMovies = [{ id: 2, name: 'Hindi Movie', originalLanguageCode: 'hi', typeId: 1, videoType: 1 }];
  const onSeeAllPress = jest.fn();
  let renderer: ReactTestRenderer | undefined;

  try {
    await act(async () => {
      renderer = create(
        <MainTypeRails
          portalMode="all_indian"
          selectedTypeId={MAIN_TYPE_IDS.MOVIES}
          selectedIndianLanguage="all"
          continueWatching={[]}
          moviesPool={[...teluguMovies, ...hindiMovies]}
          podcastsPool={[]}
          songsPool={[]}
          seriesPool={[]}
          microDramaPool={[]}
          shortsPool={[]}
          aiCinemaPool={[]}
          teluguMovies={teluguMovies}
          hindiMovies={hindiMovies}
          filteredAllItems={[...teluguMovies, ...hindiMovies]}
          filteredSections={[]}
          onItemPress={jest.fn()}
          onSeeAllPress={onSeeAllPress}
        />,
      );
    });

    renderer!.root.findByProps({ title: 'Blockbuster Telugu Movies' }).props.onSeeAllPress();
    expect(onSeeAllPress).toHaveBeenCalledWith({ title: 'Blockbuster Telugu Movies', initialItems: teluguMovies });
    expect(renderer!.root.findByProps({ title: 'Popular Hindi Cinema Hits' }).props.items).toBe(hindiMovies);
  } finally {
    await act(async () => { renderer?.unmount(); });
  }
});
