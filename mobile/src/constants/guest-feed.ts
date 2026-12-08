/** gnodev's test1, which the dSocial gnodev networks (Berty, local) use for demo posts. */
export const GNODEV_TEST1 = "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5";

/**
 * The account whose home feed a guest reads on this network: its own editorial account when it has one,
 * else test1 (also for a custom network stored before networks had a guest feed).
 */
export const guestFeedAddress = (network: { guestFeed?: string }): string => network.guestFeed || GNODEV_TEST1;
