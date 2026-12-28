// The letter of an avatar: the first whole character, an emoji included; '' for a blank name.
export const initial = (name: string) => (new Intl.Segmenter().segment(name.trim()).containing(0)?.segment ?? '').toUpperCase();
