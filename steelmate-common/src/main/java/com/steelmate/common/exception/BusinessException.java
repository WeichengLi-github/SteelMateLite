package com.steelmate.common.exception;

/**
 * 统一业务异常
 */
public class BusinessException extends RuntimeException {
    public BusinessException(String message) {
        super(message);
    }
}
