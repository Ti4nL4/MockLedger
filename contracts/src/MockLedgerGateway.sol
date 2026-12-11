// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

/// @title MockLedgerGateway
/// @notice Holds no token inventory: valid invoice payments are forwarded straight to
///         `hotWallet`. Tokens sent here by mistake can only be rescued to `hotWallet`.
contract MockLedgerGateway is Ownable, ReentrancyGuard, EIP712 {
    using SafeERC20 for IERC20;

    struct Invoice {
        bytes32 paymentId;
        address merchant;
        address token;
        uint256 amount;
        uint256 expiry;
    }

    address public immutable hotWallet;
    address public invoiceSigner;
    address public ops;

    mapping(address => bool) public allowedTokens;
    mapping(bytes32 => bool) public processedPayments;

    event PaymentReceived(
        bytes32 indexed paymentId, address indexed merchant, address indexed payer, address token, uint256 amount
    );
    event InvoiceSignerUpdated(address indexed previous, address indexed current);
    event TokenAllowed(address indexed token, bool allowed);
    event TokenRescued(address indexed token, uint256 amount);

    modifier onlyOps() {
        // TODO(M2)
        _;
    }

    constructor(address owner_, address hotWallet_, address invoiceSigner_, address ops_)
        Ownable(owner_)
        EIP712("MockLedgerGateway", "1")
    {
        hotWallet = hotWallet_;
        invoiceSigner = invoiceSigner_;
        ops = ops_;
    }

    function payInvoice(Invoice calldata inv, bytes calldata sig) external nonReentrant {
        // TODO(M2): allowlist, amount > 0, expiry, replay, EIP-712 signature, forward, emit.
    }

    function rescueToken(address token, uint256 amount) external onlyOps nonReentrant {
        // TODO(M2): transfer only to hotWallet.
    }

    function setInvoiceSigner(address newSigner) external onlyOwner {
        // TODO(M2)
    }

    function setAllowedToken(address token, bool allowed) external onlyOwner {
        // TODO(M2)
    }
}
