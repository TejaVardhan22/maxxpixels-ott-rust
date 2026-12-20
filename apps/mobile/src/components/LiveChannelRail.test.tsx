import React from 'react';
import { act, create, type ReactTestRenderer } from 'react-test-renderer';
import { LiveChannelRail } from './LiveChannelRail';
import { ContentRailHeader } from './ContentRail';

jest.mock('./ContentRail', () => ({
  ContentRailHeader: () => null,
}));
jest.mock('./LiveChannelArtwork', () => ({
  ChannelArtwork: () => null,
}));

test('hides the entire Live TV rail when empty and displays it when channels arrive', async () => {
  const onWatch = jest.fn();
  const onSeeAll = jest.fn();
  const channel = { id: 12, name: 'Live Channel', isLive: true, requiresSubscription: false };
  const rail = (channels: typeof channel[]) => (
    <LiveChannelRail title="Kannada Live TV" channels={channels} onWatch={onWatch} onSeeAll={onSeeAll} />
  );
  let renderer: ReactTestRenderer | undefined;

  try {
    await act(async () => { renderer = create(rail([])); });
    expect(renderer!.toJSON()).toBeNull();

    await act(async () => { renderer!.update(rail([channel])); });
    expect(renderer!.toJSON()).not.toBeNull();
    const header = renderer!.root.findByType(ContentRailHeader);
    expect(header.props.title).toBe('Kannada Live TV');
    header.props.onSeeAllPress();
    expect(onSeeAll).toHaveBeenCalledTimes(1);
    const watchButton = renderer!.root.findAllByProps({ accessibilityLabel: 'Watch Live Channel live' })
      .find(node => typeof node.props.onPress === 'function');
    expect(watchButton).toBeDefined();
    watchButton!.props.onPress();
    expect(onWatch).toHaveBeenCalledWith(channel.id);

    await act(async () => { renderer!.update(rail([])); });
    expect(renderer!.toJSON()).toBeNull();
  } finally {
    await act(async () => { renderer?.unmount(); });
  }
});
