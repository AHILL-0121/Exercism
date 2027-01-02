export class BankAccount {
  #balance = 0;
  #isOpen = false;

  open() {
    if (this.#isOpen) throw new ValueError();
    this.#isOpen = true;
    this.#balance = 0;
  }

  close() {
    this.#assertOpen();
    this.#isOpen = false;
  }

  deposit(amount) {
    this.#assertOpen();
    this.#assertValidAmount(amount);
    this.#balance += amount;
  }

  withdraw(amount) {
    this.#assertOpen();
    this.#assertValidAmount(amount);
    if (amount > this.#balance) throw new ValueError();
    this.#balance -= amount;
  }

  get balance() {
    this.#assertOpen();
    return this.#balance;
  }

  #assertOpen() {
    if (!this.#isOpen) throw new ValueError();
  }

  #assertValidAmount(amount) {
    if (amount < 0) throw new ValueError();
  }
}

export class ValueError extends Error {
  constructor() {
    super('Bank account error');
  }
}