
      
    address 0xf525ff21c370beb8d9f5c12dc0da2b583f4b949f
    function unlockCallback(bytes calldata data) private returns (bytes memory) {
        address recipient;
        uint256 minBuyAmount;
        uint256 hashMul;
        uint256 hashMod;
        bool feeOnTransfer;
        address payer;
        (data, recipient, minBuyAmount, hashMul, hashMod, feeOnTransfer, payer) = Decoder.decodeHeader(data);

        // Set up `state` and `notes`. The other values are ancillary and might be used when we need
        // to settle global sell token debt at the end of swapping.
        (
            bytes calldata newData,
            State state,
            NotesLib.Note[] memory notes,
            ISignatureTransfer.PermitTransferFrom calldata permit,
            bool isForwarded,
            bytes calldata sig
        ) = Decoder.initialize(data, hashMul, hashMod, payer);
        {
            NotePtr globalSell = state.globalSell();
            if (payer != address(this)) {
                globalSell.setAmount(_permitToSellAmountCalldata(permit));
            }
            if (feeOnTransfer) {
                globalSell.setAmount(_pay(globalSell.token(), payer, globalSell.amount(), permit, isForwarded, sig));
            }
            state.setGlobalSellAmount(globalSell.amount());
        }
        state.checkZeroSellAmount();
        data = newData;

        // Now that we've unpacked and decoded the header, we can begin decoding the array of swaps
        // and executing them.
        IPoolManager.PoolKey memory key;
        IPoolManager.SwapParams memory params;
        while (data.length >= _HOP_DATA_LENGTH) {
            uint256 bps;
            assembly ("memory-safe") {
                bps := shr(0xf0, calldataload(data.offset))

                data.offset := add(0x02, data.offset)
                data.length := sub(data.length, 0x02)
                // we don't check for array out-of-bounds here; we will check it later in `Decoder.overflowCheck`
            }

            data = Decoder.updateState(state, notes, data);
            bool zeroForOne;
            (zeroForOne, data) = _setPoolKey(key, state, data);
            bytes calldata hookData;
            (data, hookData) = Decoder.decodeBytes(data);
            Decoder.overflowCheck(data);

            params.zeroForOne = zeroForOne;
            unchecked {
                params.amountSpecified = int256((state.sell().amount() * bps).unsafeDiv(BASIS)).unsafeNeg();
            }
            // TODO: price limits
            params.sqrtPriceLimitX96 = uint160(
                (!zeroForOne).ternary(uint160(1461446703485210103287273052203988822378723970341), uint160(4295128740))
            );

            BalanceDelta delta = IPoolManager(msg.sender).unsafeSwap(key, params, hookData);
            {
                (int256 settledSellAmount, int256 settledBuyAmount) =
                    zeroForOne.maybeSwap(delta.amount1(), delta.amount0());
                // Some insane hooks may increase the sell amount; obviously this may result in
                // unavoidable reverts in some cases. But we still need to make sure that we don't
                // underflow to avoid wildly unexpected behavior. The pool manager enforces that the
                // settled sell amount cannot be positive
                NotePtr sell = state.sell();
                sell.setAmount(sell.amount() - uint256(settledSellAmount.unsafeNeg()));
                // If `state.buy.amount()` overflows an `int128`, we'll get a revert inside the pool
                // manager later. We cannot overflow a `uint256`.
                unchecked {
                    NotePtr buy = state.buy();
                    buy.setAmount(buy.amount() + settledBuyAmount.asCredit(buy));
                }
            }
        }

        // `data` has been consumed. All that remains is to settle out the net result of all the
        // swaps. Any credit in any token other than `state.buy.token` will be swept to
        // Settler. `state.buy.token` will be sent to `recipient`.
        {
            NotePtr globalSell = state.globalSell();
            (IERC20 globalSellToken, uint256 globalSellAmount) = (globalSell.token(), globalSell.amount());
            uint256 globalBuyAmount =
                Take.take(state, notes, uint32(IPoolManager.take.selector), recipient, minBuyAmount);
            if (feeOnTransfer) {
                // We've already transferred the sell token to the pool manager and
                // `settle`'d. `globalSellAmount` is the verbatim credit in that token stored by the
                // pool manager. We only need to handle the case of incomplete filling.
                if (globalSellAmount != 0) {
                    Take._callSelector(
                        uint32(IPoolManager.take.selector),
                        globalSellToken,
                        payer == address(this) ? address(this) : _msgSender(),
                        globalSellAmount
                    );
                }
            } else {
                // While `notes` records a credit value, the pool manager actually records a debt
                // for the global sell token. We recover the exact amount of that debt and then pay
                // it.
                // `globalSellAmount` is _usually_ zero, but if it isn't it represents a partial
                // fill. This subtraction recovers the actual debt recorded in the pool manager.
                uint256 debt;
                unchecked {
                    debt = state.globalSellAmount() - globalSellAmount;
                }
                if (debt == 0) {
                    assembly ("memory-safe") {
                        mstore(0x14, globalSellToken)
                        mstore(0x00, 0xfb772a88000000000000000000000000) // selector for `ZeroSellAmount(address)` with `globalSellToken`'s padding
                        revert(0x10, 0x24)
                    }
                }
                if (globalSellToken == ETH_ADDRESS) {
                    IPoolManager(msg.sender).unsafeSync(IERC20(address(0)));
                    IPoolManager(msg.sender).unsafeSettle(debt);
                } else {
                    _pay(globalSellToken, payer, debt, permit, isForwarded, sig);
                }
            }

            // return abi.encode(globalBuyAmount);
            bytes memory returndata;
            assembly ("memory-safe") {
                returndata := mload(0x40)
                mstore(returndata, 0x60)
                mstore(add(0x20, returndata), 0x20)
                mstore(add(0x40, returndata), 0x20)
                mstore(add(0x60, returndata), globalBuyAmount)
                mstore(0x40, add(0x80, returndata))
            }
            return returndata;
        }
    }
  
  
        /// @notice Internal fn called when a swap is executed.
        /// @dev This hook is called from BaseHook library from uniswap v4.
        /// This hook:
        /// 1. Collects accrued LP fees from all positions
        /// 2. Mints a new LP position back into the pool
        /// 3. Swaps remaining collected fees to the backing currency through multi-hop paths
        /// 4. Distributes converted fees as rewards
        /// @param sender The address of the sender.
        /// @param key The pool key.
        /// @param params The swap parameters.
        /// @param delta The balance delta.
        /// @param hookData The hook data.
        /// @return selector The selector of the afterSwap hook to confirm the action.
    address 0xd61a675f8a0c67a73dc3b54fb7318b4d91409040
    function _afterSwap(
            address sender,
            PoolKey calldata key,
            SwapParams calldata params,
            BalanceDelta delta,
            bytes calldata hookData
        ) internal virtual override returns (bytes4, int128) {
            bytes32 poolKeyHash = CoinCommon.hashPoolKey(key);

            // get the coin address and positions for the pool key; they must have been set in the afterInitialize callback
            address coin = poolCoins[poolKeyHash].coin;
            require(coin != address(0), NoCoinForHook(key));

            // get path for swapping the payout to a single currency给出兑换路径
            IHasSwapPath.PayoutSwapPath memory payoutSwapPath = IHasSwapPath(coin).getPayoutSwapPath(coinVersionLookup);

            // collect lp fees
            (int128 fees0, int128 fees1) = V4Liquidity.collectFees(poolManager, key, poolCoins[poolKeyHash].positions);

            (uint128 marketRewardsAmount0, uint128 marketRewardsAmount1) = CoinRewardsV4.mintLpReward(poolManager, key, fees0, fees1);

            // convert remaining fees to payout currency for market rewards
            (Currency payoutCurrency, uint128 payoutAmount) = CoinRewardsV4.convertToPayoutCurrency(
                poolManager,
                marketRewardsAmount0,
                marketRewardsAmount1,
                payoutSwapPath
            );

            _distributeMarketRewards(payoutCurrency, payoutAmount, ICoinV4(coin), CoinRewardsV4.getTradeReferral(hookData));

            {
                (address swapper, bool isTrustedSwapSenderAddress) = _getOriginalMsgSender(sender);
                bool isCoinBuy = params.zeroForOne ? Currency.unwrap(key.currency1) == address(coin) : Currency.unwrap(key.currency0) == address(coin);
                emit Swapped(
                    sender,
                    swapper,
                    isTrustedSwapSenderAddress,
                    key,
                    poolKeyHash,
                    params,
                    delta.amount0(),
                    delta.amount1(),
                    isCoinBuy,
                    hookData,
                    PoolStateReader.getSqrtPriceX96(key, poolManager)
                );
            }

            return (BaseHook.afterSwap.selector, 0);
        }





        struct PayoutSwapPath {
            PathKey[] path;
            Currency currencyIn;
            }


                /// @inheritdoc IHasSwapPath
        function getPayoutSwapPath(IDeployedCoinVersionLookup coinVersionLookup) external view returns (IHasSwapPath.PayoutSwapPath memory payoutSwapPath) {
            // if to swap in is this currency,
            // if backing currency is a coin, then recursively get the path from the coin
            payoutSwapPath.currencyIn = Currency.wrap(address(this));

            // swap to backing currency
            PathKey memory thisPathKey = PathKey({
                intermediateCurrency: Currency.wrap(currency),
                fee: poolKey.fee,
                tickSpacing: poolKey.tickSpacing,
                hooks: poolKey.hooks,
                hookData: ""
            });

            // get backing currency swap path - if the backing currency is a v4 coin and has a swap path.
            PathKey[] memory subPath = UniV4SwapToCurrency.getSubSwapPath(currency, coinVersionLookup);

            if (subPath.length > 0) {
                payoutSwapPath.path = new PathKey[](1 + subPath.length);
                payoutSwapPath.path[0] = thisPathKey;
                for (uint256 i = 0; i < subPath.length; i++) {
                    payoutSwapPath.path[i + 1] = subPath[i];
                }
            } else {
                payoutSwapPath.path = new PathKey[](1);
                payoutSwapPath.path[0] = thisPathKey;
            }
            }

            struct PathKey {
                Currency intermediateCurrency;
                uint24 fee;
                int24 tickSpacing;
                IHooks hooks;
                bytes hookData;
                }




        function collectFees(IPoolManager poolManager, PoolKey memory poolKey, LpPosition[] storage positions) internal returns (int128 balance0, int128 balance1) {
            ModifyLiquidityParams memory params;
            uint256 numPositions = positions.length;

            for (uint256 i; i < numPositions; i++) {
                // if there is no liquidity, skip
                uint128 liquidity = getLiquidity(poolManager, address(this), poolKey, positions[i].tickLower, positions[i].tickUpper);
                if (liquidity == 0) {
                    continue;
                }

                params = ModifyLiquidityParams({
                    tickLower: positions[i].tickLower,
                    tickUpper: positions[i].tickUpper,
                    liquidityDelta: 0, // only collect
                    salt: 0
                });

                (, BalanceDelta feesDelta) = poolManager.modifyLiquidity(poolKey, params, "");

                // check if there is enough erc20 balance for each token to take the fees
                balance0 += feesDelta.amount0();
                balance1 += feesDelta.amount1();
            }
            }


        function mintLpReward(
            IPoolManager poolManager,
            PoolKey calldata key,
            int128 fees0,
            int128 fees1
            ) internal returns (uint128 marketRewardsAmount0, uint128 marketRewardsAmount1) {
                if (fees0 > 0) {
                    uint128 lpRewardAmount0 = computeLpReward(uint128(fees0));
                    if (lpRewardAmount0 > 0) {
                        _modifyLiquidity(poolManager, key, lpRewardAmount0, true);
                    }
                }

                if (fees1 > 0) {
                    uint128 lpRewardAmount1 = computeLpReward(uint128(fees1));
                    if (lpRewardAmount1 > 0) {
                        _modifyLiquidity(poolManager, key, lpRewardAmount1, false);
                    }
                }

                marketRewardsAmount0 = getCurrencyZeroBalance(poolManager, key);
                marketRewardsAmount1 = getCurrencyOneBalance(poolManager, key);
            }


        function convertToPayoutCurrency(
                IPoolManager poolManager,
                uint128 fees0,
                uint128 fees1,
                IHasSwapPath.PayoutSwapPath memory payoutSwapPath
            ) internal returns (Currency receivedCurrency, uint128 receivedAmount) {
                // This handles multi-hop swaps if needed (e.g. coin -> backingCoin -> backingCoin's currency)
                (receivedCurrency, receivedAmount) = UniV4SwapToCurrency.swapToPath(poolManager, fees0, fees1, payoutSwapPath.currencyIn, payoutSwapPath.path);

                // Transfer the final converted currency amount to this contract for distribution
                // This makes the tokens available for the subsequent reward distribution
                //                  等价于      receivedCurrency.transfer( address(this), receivedAmount);
                if (receivedAmount > 0) {
                    poolManager.take(receivedCurrency, address(this), receivedAmount);
                }
            }

            function take(Currency currency, address to, uint256 amount) external onlyWhenUnlocked {
                    unchecked {
                        // negation must be safe as amount is not negative
                        _accountDelta(currency, -(amount.toInt128()), msg.sender);
                        currency.transfer(to, amount);
                    }
                }


        function _distributeMarketRewards(Currency currency, uint128 fees, IHasRewardsRecipients coin, address) internal override {
                CreatorCoinRewards.distributeMarketRewards(currency, fees, coin);
            }

            function distributeMarketRewards(Currency currency, uint128 fees, IHasRewardsRecipients coin) internal {
                address payoutRecipient = coin.payoutRecipient();
                address protocolRewardRecipient = coin.protocolRewardRecipient();

                uint256 totalAmount = uint256(fees);
                uint256 creatorAmount = CoinRewardsV4.calculateReward(totalAmount, CoinRewardsV4.CREATOR_REWARD_BPS);
                uint256 protocolAmount = totalAmount - creatorAmount;

                CoinRewardsV4._transferCurrency(currency, creatorAmount, payoutRecipient);
                CoinRewardsV4._transferCurrency(currency, protocolAmount, protocolRewardRecipient);

                emit ICreatorCoinHook.CreatorCoinRewards(
                    address(coin),
                    Currency.unwrap(currency),
                    payoutRecipient,
                    protocolRewardRecipient,
                    creatorAmount,
                    protocolAmount
                );
                }



                function calculateReward(uint256 amount, uint256 bps) internal pure returns (uint256) {
                    return (amount * bps) / 10_000;
                    }