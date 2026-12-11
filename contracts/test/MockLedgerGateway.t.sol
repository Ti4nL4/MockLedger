// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

// TODO(M2): unit, fuzz and invariant tests:
//   - valid payInvoice: hotWallet += amount, gateway balance unchanged
//   - token outside allowlist, bad/expired signature, rotated signer -> revert
//   - duplicate paymentId -> revert
//   - rescueToken only by ops and only to hotWallet
