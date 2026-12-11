import { createConfig, http, injected } from "wagmi";
import { anvil, sepolia } from "wagmi/chains";

export const wagmiConfig = createConfig({
  chains: [anvil, sepolia],
  connectors: [injected()],
  transports: {
    [anvil.id]: http(process.env.NEXT_PUBLIC_RPC_URL ?? "http://localhost:8545"),
    [sepolia.id]: http(),
  },
  ssr: true,
});
