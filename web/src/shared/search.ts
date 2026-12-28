export const matching = <T extends { name: string }>(items: T[], search: string) =>
  items.filter((item) => item.name.toLowerCase().includes(search.trim().toLowerCase()))
