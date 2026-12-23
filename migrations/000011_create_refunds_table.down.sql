DROP TABLE IF EXISTS refunds;
DROP FUNCTION cinema_check_refund();
DROP TRIGGER keep_successful_payment ON payments;
DROP FUNCTION cinema_keep_successful_payment();
