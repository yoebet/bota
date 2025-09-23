package eth

import (
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func dial() {

	client, err := ethclient.Dial("https://cloudflare-eth.com")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("we have a connection")
	_ = client // we'll use this in the upcoming sections
}

func addr() {
	address := common.HexToAddress("0x71c7656ec7ab88b098defb751b7401b5f6d8976f")

	fmt.Println(address.Hex()) // 0x71C7656EC7ab88b098defB751B7401B5f6d8976F
	//fmt.Println(address.Hash().Hex()) // 0x00000000000000000000000071c7656ec7ab88b098defb751b7401b5f6d8976f
	fmt.Println(address.Bytes()) // [113 199 101 110 199 171 136 176 152 222 251 117 27 116 1 181 246 216 151 111]
}

func evdec() {
	logTransferSig := []byte("Transfer(address,address,uint256)")
	LogApprovalSig := []byte("Approval(address,address,uint256)")
	logTransferSigHash := crypto.Keccak256Hash(logTransferSig)
	logApprovalSigHash := crypto.Keccak256Hash(LogApprovalSig)
	fmt.Println(logTransferSigHash.Hex())
	fmt.Println(logApprovalSigHash.Hex())
}

// LogTransfer ..
type LogTransfer struct {
	From   common.Address
	To     common.Address
	Tokens *big.Int
}

// LogApproval ..
type LogApproval struct {
	TokenOwner common.Address
	Spender    common.Address
	Tokens     *big.Int
}

func decaddr() {

	//addr := common.HexToAddress("00000000000000000000000094a11745a8d33388ee635b55f43944f1202c13d4")
	//fmt.Printf(addr.Hex())

	decodedBytes, err := hexutil.Decode("0x00000000000000000000000000000000000000000000000047cef50b1e797400")
	if err != nil {
		fmt.Println("Error decoding hex:", err)
		return
	}

	reconstructedBigInt := new(big.Int).SetBytes(decodedBytes)
	fmt.Println(reconstructedBigInt)

	etherAmount := new(big.Float).SetInt(reconstructedBigInt)
	etherAmount = etherAmount.Quo(etherAmount, big.NewFloat(1e18))
	fmt.Printf("Transferred amount (in Ether): %s\n", etherAmount.String())
}

func TestClient() {
	decaddr()
}
